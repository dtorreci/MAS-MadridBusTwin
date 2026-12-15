package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultCatastroURL     = "https://www.catastro.hacienda.gob.es/INSPIRE/Buildings/28/28900-MADRID/A.ES.SDGC.BU.28900.zip"
	DefaultBuildingGridDeg = 0.01
)

// DefaultNorthCatastroURLs lists the INSPIRE 3D building archives for Alcobendas (28006)
// and San Sebastián de los Reyes (28134).
var DefaultNorthCatastroURLs = []string{
	"https://www.catastro.hacienda.gob.es/INSPIRE/Buildings/28/28006-ALCOBENDAS/A.ES.SDGC.BU.28006.zip",
	"https://www.catastro.hacienda.gob.es/INSPIRE/Buildings/28/28134-SAN%20SEBASTIAN%20DE%20LOS%20REYES/A.ES.SDGC.BU.28134.zip",
}

// BBox represents a WGS84 bounding box.
type BBox struct {
	MinLon float64 `json:"min_lon"`
	MinLat float64 `json:"min_lat"`
	MaxLon float64 `json:"max_lon"`
	MaxLat float64 `json:"max_lat"`
}

// BuildingTileMeta describes one spatial grid tile in buildings_index.json.
// Includes both canonical keys (key, total_buildings, grid_deg) and
// gateway aliases (tile_id, buildings_count, grid_step_deg).
type BuildingTileMeta struct {
	Key    string  `json:"key"`
	TileID string  `json:"tile_id"`
	File   string  `json:"file"`
	MinLon float64 `json:"min_lon"`
	MinLat float64 `json:"min_lat"`
	MaxLon float64 `json:"max_lon"`
	MaxLat float64 `json:"max_lat"`
	Count  int     `json:"count"`
}

// BuildingsIndex describes all generated Madrid Catastro 3D building tiles.
type BuildingsIndex struct {
	Source         string             `json:"source"`
	CRS            string             `json:"crs"`
	GeneratedAt    string             `json:"generated_at"`
	TotalBuildings int                `json:"total_buildings"`
	BuildingsCount int                `json:"buildings_count"`
	TilesCount     int                `json:"tiles_count"`
	GridDeg        float64            `json:"grid_deg"`
	GridStepDeg    float64            `json:"grid_step_deg"`
	BBox           BBox               `json:"bbox"`
	Tiles          []BuildingTileMeta `json:"tiles"`
}

type geoJSONGeometry struct {
	Type        string         `json:"type"`
	Coordinates [][][2]float64 `json:"coordinates"`
}

type geoJSONFeature struct {
	Type       string          `json:"type"`
	ID         string          `json:"id"`
	Properties map[string]any  `json:"properties"`
	Geometry   geoJSONGeometry `json:"geometry"`
}

type geoJSONFeatureCollection struct {
	Type     string           `json:"type"`
	Features []geoJSONFeature `json:"features"`
}

type downloadMeta struct {
	URL           string `json:"url"`
	ETag          string `json:"etag"`
	ContentLength int64  `json:"content_length"`
	DownloadedAt  string `json:"downloaded_at"`
}

// EPSG25830ToWGS84 converts ETRS89 / UTM Zone 30N (EPSG:25830) planar coordinates
// in meters to WGS84 (longitude, latitude) in decimal degrees using pure-Go
// Transverse Mercator inverse projection math.
func EPSG25830ToWGS84(easting, northing float64) (lon, lat float64) {
	const (
		a             = 6378137.0
		f             = 1.0 / 298.257222101 // GRS80 flattening
		k0            = 0.9996
		lon0Deg       = -3.0 // UTM Zone 30N central meridian
		falseEasting  = 500000.0
		falseNorthing = 0.0
	)

	lon0 := lon0Deg * math.Pi / 180.0
	e2 := 2*f - f*f
	ep2 := e2 / (1.0 - e2)

	x := easting - falseEasting
	y := northing - falseNorthing

	m := y / k0
	mu := m / (a * (1.0 - e2/4.0 - 3.0*e2*e2/64.0 - 5.0*e2*e2*e2/256.0))

	e1 := (1.0 - math.Sqrt(1.0-e2)) / (1.0 + math.Sqrt(1.0-e2))
	j1 := 3.0*e1/2.0 - 27.0*math.Pow(e1, 3)/32.0
	j2 := 21.0*e1*e1/16.0 - 55.0*math.Pow(e1, 4)/32.0
	j3 := 151.0 * math.Pow(e1, 3) / 96.0
	j4 := 1097.0 * math.Pow(e1, 4) / 512.0

	phi1 := mu + j1*math.Sin(2.0*mu) + j2*math.Sin(4.0*mu) + j3*math.Sin(6.0*mu) + j4*math.Sin(8.0*mu)

	sinPhi1 := math.Sin(phi1)
	cosPhi1 := math.Cos(phi1)
	tanPhi1 := math.Tan(phi1)

	c1 := ep2 * cosPhi1 * cosPhi1
	t1 := tanPhi1 * tanPhi1
	denom := 1.0 - e2*sinPhi1*sinPhi1
	n1 := a / math.Sqrt(denom)
	r1 := a * (1.0 - e2) / math.Pow(denom, 1.5)
	d := x / (n1 * k0)

	d2 := d * d
	d3 := d2 * d
	d4 := d3 * d
	d5 := d4 * d
	d6 := d5 * d

	latRad := phi1 - (n1*tanPhi1/r1)*(d2/2.0-
		(5.0+3.0*t1+10.0*c1-4.0*c1*c1-9.0*ep2)*d4/24.0+
		(61.0+90.0*t1+298.0*c1+45.0*t1*t1-252.0*ep2-3.0*c1*c1)*d6/720.0)

	lonRad := lon0 + (d-
		(1.0+2.0*t1+c1)*d3/6.0+
		(5.0-2.0*c1+28.0*t1-3.0*c1*c1+8.0*ep2+24.0*t1*t1)*d5/120.0)/cosPhi1

	lon = lonRad * 180.0 / math.Pi
	lat = latRad * 180.0 / math.Pi
	return lon, lat
}

func roundCoord(v float64) float64 {
	return math.Round(v*1e6) / 1e6
}

func roundHeight(v float64) float64 {
	return math.Round(v*10) / 10
}

// iso88591Reader converts ISO-8859-1 bytes to UTF-8 on the fly without external deps.
type iso88591Reader struct {
	r   *bufio.Reader
	buf [2]byte
	off int
	n   int
}

func newISO88591Reader(r io.Reader) io.Reader {
	return &iso88591Reader{r: bufio.NewReaderSize(r, 64*1024)}
}

func (ir *iso88591Reader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	written := 0
	for written < len(p) {
		if ir.off < ir.n {
			k := copy(p[written:], ir.buf[ir.off:ir.n])
			ir.off += k
			written += k
			continue
		}
		b, err := ir.r.ReadByte()
		if err != nil {
			if written > 0 {
				return written, nil
			}
			return 0, err
		}
		if b < 0x80 {
			p[written] = b
			written++
		} else {
			ir.buf[0] = 0xC0 | (b >> 6)
			ir.buf[1] = 0x80 | (b & 0x3F)
			ir.off = 0
			ir.n = 2
		}
	}
	return written, nil
}

func xmlCharsetReader(charset string, input io.Reader) (io.Reader, error) {
	c := strings.ToLower(strings.TrimSpace(charset))
	switch c {
	case "iso-8859-1", "latin1", "latin-1", "iso_8859-1", "windows-1252", "cp1252":
		return newISO88591Reader(input), nil
	case "utf-8", "utf8", "":
		return input, nil
	default:
		return newISO88591Reader(input), nil
	}
}

// downloadWithCache downloads srcURL into destPath (using ETag/Content-Length
// conditional skip unless forceRefresh). Also supports file:// and local paths.
func downloadWithCache(ctx context.Context, client *http.Client, srcURL, destPath string, forceRefresh bool) (string, error) {
	srcURL = strings.TrimSpace(srcURL)
	if srcURL == "" {
		return "", fmt.Errorf("empty download url")
	}

	if strings.HasPrefix(srcURL, "file://") {
		localPath := strings.TrimPrefix(srcURL, "file://")
		if _, err := os.Stat(localPath); err != nil {
			return "", err
		}
		return localPath, nil
	}
	if !strings.HasPrefix(srcURL, "http://") && !strings.HasPrefix(srcURL, "https://") {
		if _, err := os.Stat(srcURL); err == nil {
			return srcURL, nil
		}
		return "", fmt.Errorf("unsupported url scheme: %s", srcURL)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return "", err
	}

	metaPath := destPath + ".meta.json"
	st, statErr := os.Stat(destPath)
	cachedExists := statErr == nil && st.Size() > 0

	var oldMeta downloadMeta
	if raw, err := os.ReadFile(metaPath); err == nil {
		_ = json.Unmarshal(raw, &oldMeta)
	}

	if cachedExists && !forceRefresh {
		headReq, err := http.NewRequestWithContext(ctx, http.MethodHead, srcURL, nil)
		if err == nil {
			headReq.Header.Set("User-Agent", "MAS-MadridBusTwin-Bindu-BPR/1.0")
			headResp, hErr := client.Do(headReq)
			if hErr == nil {
				headResp.Body.Close()
				if headResp.StatusCode >= 200 && headResp.StatusCode < 300 {
					remoteETag := strings.TrimSpace(headResp.Header.Get("ETag"))
					remoteLen := headResp.ContentLength
					sizeMatch := remoteLen <= 0 || remoteLen == st.Size()
					etagMatch := remoteETag == "" || oldMeta.ETag == "" || remoteETag == oldMeta.ETag
					if sizeMatch && etagMatch {
						return destPath, nil
					}
				} else if headResp.StatusCode == http.StatusNotModified {
					return destPath, nil
				}
			} else if st.Size() > 1024 {
				// Offline / transient network fallback when cached file already exists.
				return destPath, nil
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srcURL, nil)
	if err != nil {
		if cachedExists {
			return destPath, nil
		}
		return "", err
	}
	req.Header.Set("User-Agent", "MAS-MadridBusTwin-Bindu-BPR/1.0")
	resp, err := client.Do(req)
	if err != nil {
		if cachedExists {
			return destPath, nil
		}
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if cachedExists {
			return destPath, nil
		}
		return "", fmt.Errorf("download %s: HTTP %d", srcURL, resp.StatusCode)
	}

	tmpPath := destPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return "", err
	}
	buf := make([]byte, 256*1024)
	n, copyErr := io.CopyBuffer(f, resp.Body, buf)
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return "", copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return "", closeErr
	}
	if n == 0 {
		_ = os.Remove(tmpPath)
		return "", fmt.Errorf("downloaded empty file from %s", srcURL)
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return "", err
	}

	newMeta := downloadMeta{
		URL:           srcURL,
		ETag:          strings.TrimSpace(resp.Header.Get("ETag")),
		ContentLength: n,
		DownloadedAt:  time.Now().UTC().Format(time.RFC3339),
	}
	if mb, err := json.Marshal(newMeta); err == nil {
		_ = os.WriteFile(metaPath, mb, 0o644)
	}

	return destPath, nil
}

type tileAccumulator struct {
	key      string
	minLon   float64
	minLat   float64
	maxLon   float64
	maxLat   float64
	features []geoJSONFeature
}

// IngestCatastro3D downloads (or reuses cached) Catastro INSPIRE ZIP(s) for Madrid 28900
// and (by default) northern municipalities (Alcobendas 28006, San Sebastián de los Reyes 28134),
// streams GML building geometries with bounded memory, transforms EPSG:25830 -> WGS84,
// writes spatial grid tiles under <artifactsDir>/buildings_tiles/, and atomically
// updates <artifactsDir>/buildings_index.json.
func IngestCatastro3D(ctx context.Context, client *http.Client, artifactsDir, catastroURL string, forceRefresh bool) (*BuildingsIndex, error) {
	var urls []string
	trimmedURL := strings.TrimSpace(catastroURL)
	if trimmedURL == "" || trimmedURL == DefaultCatastroURL {
		urls = append(urls, DefaultCatastroURL)
		if !strings.EqualFold(strings.TrimSpace(os.Getenv("MADRIDBUS_INCLUDE_NORTH")), "false") {
			urls = append(urls, DefaultNorthCatastroURLs...)
		}
	} else {
		for _, part := range strings.Split(catastroURL, ",") {
			if u := strings.TrimSpace(part); u != "" {
				urls = append(urls, u)
			}
		}
	}
	if len(urls) == 0 {
		urls = []string{DefaultCatastroURL}
	}

	const gridDeg = DefaultBuildingGridDeg
	tiles := make(map[string]*tileAccumulator, 512)
	globalBBox := BBox{MinLon: 180, MinLat: 90, MaxLon: -180, MaxLat: -90}
	totalBuildings := 0
	seqCounter := 0

	addFeature := func(id string, floors int, explicitHeight float64, rings [][][2]float64) {
		for idx, ring := range rings {
			if len(ring) < 4 {
				continue
			}
			fID := id
			if idx > 0 {
				fID = fmt.Sprintf("%s#%d", id, idx+1)
			}
			if fID == "" {
				seqCounter++
				fID = fmt.Sprintf("cat-%d", seqCounter)
			}

			heightM := math.Max(float64(floors)*3.2, explicitHeight)
			if heightM < 6.0 {
				heightM = 6.0
			}
			heightM = roundHeight(heightM)

			var sumLon, sumLat float64
			fMinLon, fMinLat := 180.0, 90.0
			fMaxLon, fMaxLat := -180.0, -90.0
			// Exclude closing duplicate vertex from centroid average when closed
			countPts := len(ring) - 1
			if countPts < 1 {
				countPts = len(ring)
			}
			for i := 0; i < len(ring); i++ {
				pt := ring[i]
				if i < countPts {
					sumLon += pt[0]
					sumLat += pt[1]
				}
				if pt[0] < fMinLon {
					fMinLon = pt[0]
				}
				if pt[0] > fMaxLon {
					fMaxLon = pt[0]
				}
				if pt[1] < fMinLat {
					fMinLat = pt[1]
				}
				if pt[1] > fMaxLat {
					fMaxLat = pt[1]
				}
			}
			cLon := sumLon / float64(countPts)
			cLat := sumLat / float64(countPts)
			gx := int(math.Floor(cLon / gridDeg))
			gy := int(math.Floor(cLat / gridDeg))
			key := fmt.Sprintf("%d_%d", gx, gy)

			ta := tiles[key]
			if ta == nil {
				ta = &tileAccumulator{
					key:    key,
					minLon: fMinLon,
					minLat: fMinLat,
					maxLon: fMaxLon,
					maxLat: fMaxLat,
				}
				tiles[key] = ta
			} else {
				if fMinLon < ta.minLon {
					ta.minLon = fMinLon
				}
				if fMinLat < ta.minLat {
					ta.minLat = fMinLat
				}
				if fMaxLon > ta.maxLon {
					ta.maxLon = fMaxLon
				}
				if fMaxLat > ta.maxLat {
					ta.maxLat = fMaxLat
				}
			}

			if fMinLon < globalBBox.MinLon {
				globalBBox.MinLon = fMinLon
			}
			if fMinLat < globalBBox.MinLat {
				globalBBox.MinLat = fMinLat
			}
			if fMaxLon > globalBBox.MaxLon {
				globalBBox.MaxLon = fMaxLon
			}
			if fMaxLat > globalBBox.MaxLat {
				globalBBox.MaxLat = fMaxLat
			}

			ta.features = append(ta.features, geoJSONFeature{
				Type: "Feature",
				ID:   fID,
				Properties: map[string]any{
					"id":       fID,
					"height_m": heightM,
					"floors":   floors,
				},
				Geometry: geoJSONGeometry{
					Type:        "Polygon",
					Coordinates: [][][2]float64{ring},
				},
			})
			totalBuildings++
		}
	}

	for idx, u := range urls {
		baseName := filepath.Base(strings.Split(u, "?")[0])
		if !strings.HasSuffix(strings.ToLower(baseName), ".zip") {
			baseName = fmt.Sprintf("catastro_%d.zip", idx)
		}
		rawPath := filepath.Join(artifactsDir, "raw", baseName)
		zipPath, err := downloadWithCache(ctx, client, u, rawPath, forceRefresh)
		if err != nil {
			// If a secondary northern archive fails transiently while primary succeeded, log/skip only if idx > 0
			if idx > 0 && totalBuildings > 0 {
				continue
			}
			return nil, fmt.Errorf("catastro download failed (%s): %w", u, err)
		}
		if err := processCatastroZip(ctx, zipPath, addFeature, &totalBuildings); err != nil {
			if idx > 0 && totalBuildings > 0 {
				continue
			}
			return nil, err
		}
	}

	if totalBuildings == 0 {
		return nil, fmt.Errorf("catastro archives yielded 0 building polygons")
	}

	catastroSource := strings.Join(urls, ",")

	tilesDir := filepath.Join(artifactsDir, "buildings_tiles")
	stageDir := filepath.Join(artifactsDir, "buildings_tiles.staging")
	_ = os.RemoveAll(stageDir)
	if err := os.MkdirAll(stageDir, 0o755); err != nil {
		return nil, err
	}

	keys := make([]string, 0, len(tiles))
	for k := range tiles {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	tileMetas := make([]BuildingTileMeta, 0, len(keys))
	for _, k := range keys {
		ta := tiles[k]
		fc := geoJSONFeatureCollection{
			Type:     "FeatureCollection",
			Features: ta.features,
		}
		data, err := json.Marshal(fc)
		if err != nil {
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
		fileName := k + ".json"
		if err := os.WriteFile(filepath.Join(stageDir, fileName), data, 0o644); err != nil {
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
		tileMetas = append(tileMetas, BuildingTileMeta{
			Key:    k,
			TileID: k,
			File:   filepath.ToSlash(filepath.Join("buildings_tiles", fileName)),
			MinLon: roundCoord(ta.minLon),
			MinLat: roundCoord(ta.minLat),
			MaxLon: roundCoord(ta.maxLon),
			MaxLat: roundCoord(ta.maxLat),
			Count:  len(ta.features),
		})
	}

	oldBackup := filepath.Join(artifactsDir, "buildings_tiles.old")
	_ = os.RemoveAll(oldBackup)
	if _, err := os.Stat(tilesDir); err == nil {
		if err := os.Rename(tilesDir, oldBackup); err != nil {
			_ = os.RemoveAll(stageDir)
			return nil, err
		}
	}
	if err := os.Rename(stageDir, tilesDir); err != nil {
		_ = os.Rename(oldBackup, tilesDir)
		return nil, err
	}
	_ = os.RemoveAll(oldBackup)

	idx := &BuildingsIndex{
		Source:         catastroSource,
		CRS:            "WGS84",
		GeneratedAt:    time.Now().UTC().Format(time.RFC3339),
		TotalBuildings: totalBuildings,
		BuildingsCount: totalBuildings,
		TilesCount:     len(tileMetas),
		GridDeg:        gridDeg,
		GridStepDeg:    gridDeg,
		BBox: BBox{
			MinLon: roundCoord(globalBBox.MinLon),
			MinLat: roundCoord(globalBBox.MinLat),
			MaxLon: roundCoord(globalBBox.MaxLon),
			MaxLat: roundCoord(globalBBox.MaxLat),
		},
		Tiles: tileMetas,
	}

	idxBytes, err := json.Marshal(idx)
	if err != nil {
		return nil, err
	}
	idxPath := filepath.Join(artifactsDir, "buildings_index.json")
	idxTmp := idxPath + ".tmp"
	if err := os.WriteFile(idxTmp, idxBytes, 0o644); err != nil {
		return nil, err
	}
	if err := os.Rename(idxTmp, idxPath); err != nil {
		_ = os.Remove(idxTmp)
		return nil, err
	}

	return idx, nil
}

func processCatastroZip(
	ctx context.Context,
	zipPath string,
	addFeature func(id string, floors int, explicitHeight float64, rings [][][2]float64),
	totalBuildings *int,
) error {
	zr, err := zip.OpenReader(zipPath)
	if err != nil {
		return fmt.Errorf("catastro zip open failed (%s): %w", zipPath, err)
	}
	defer zr.Close()

	before := *totalBuildings
	var partGMLs []*zip.File
	var fallbackGMLs []*zip.File
	var nestedZips []*zip.File

	for _, f := range zr.File {
		lower := strings.ToLower(f.Name)
		switch {
		case strings.HasSuffix(lower, ".gml") && strings.Contains(lower, "buildingpart"):
			partGMLs = append(partGMLs, f)
		case strings.HasSuffix(lower, ".gml") && !strings.Contains(lower, "otherconstruction"):
			fallbackGMLs = append(fallbackGMLs, f)
		case strings.HasSuffix(lower, ".zip"):
			nestedZips = append(nestedZips, f)
		}
	}

	targets := partGMLs
	if len(targets) == 0 {
		targets = fallbackGMLs
	}

	for _, zf := range targets {
		if err := ctx.Err(); err != nil {
			return err
		}
		rc, err := zf.Open()
		if err != nil {
			return err
		}
		err = streamCatastroGML(ctx, rc, addFeature)
		_ = rc.Close()
		if err != nil {
			return fmt.Errorf("parse %s: %w", zf.Name, err)
		}
	}

	if *totalBuildings == before && len(partGMLs) > 0 && len(fallbackGMLs) > 0 {
		for _, zf := range fallbackGMLs {
			if err := ctx.Err(); err != nil {
				return err
			}
			rc, err := zf.Open()
			if err != nil {
				return err
			}
			err = streamCatastroGML(ctx, rc, addFeature)
			_ = rc.Close()
			if err != nil {
				return fmt.Errorf("parse %s: %w", zf.Name, err)
			}
		}
	}

	if *totalBuildings == before && len(nestedZips) > 0 {
		for _, nz := range nestedZips {
			if err := parseNestedCatastroZip(ctx, nz, addFeature); err != nil {
				return fmt.Errorf("parse nested zip %s: %w", nz.Name, err)
			}
		}
	}
	return nil
}

func parseNestedCatastroZip(ctx context.Context, nz *zip.File, addFeature func(id string, floors int, explicitHeight float64, rings [][][2]float64)) error {
	tmpFile, err := os.CreateTemp("", "catastro-nested-*.zip")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	defer os.Remove(tmpPath)

	rc, err := nz.Open()
	if err != nil {
		_ = tmpFile.Close()
		return err
	}
	_, copyErr := io.Copy(tmpFile, rc)
	_ = rc.Close()
	if err := tmpFile.Close(); err != nil {
		return err
	}
	if copyErr != nil {
		return copyErr
	}

	zr, err := zip.OpenReader(tmpPath)
	if err != nil {
		return err
	}
	defer zr.Close()

	for _, f := range zr.File {
		if !strings.HasSuffix(strings.ToLower(f.Name), ".gml") {
			continue
		}
		irc, err := f.Open()
		if err != nil {
			return err
		}
		err = streamCatastroGML(ctx, irc, addFeature)
		_ = irc.Close()
		if err != nil {
			return err
		}
	}
	return nil
}

func streamCatastroGML(ctx context.Context, r io.Reader, addFeature func(id string, floors int, explicitHeight float64, rings [][][2]float64)) error {
	dec := xml.NewDecoder(bufio.NewReaderSize(r, 256*1024))
	dec.CharsetReader = xmlCharsetReader

	var (
		inFeature      bool
		featureTag     string
		featureID      string
		localID        string
		refID          string
		floors         int
		explicitHeight float64
		rings          [][][2]float64

		inExterior   bool
		inInterior   bool
		inLinearRing bool
		captureText  bool
		captureTag   string
		textBuf      strings.Builder
		isNil        bool
		tokenCount   int
	)

	resetFeature := func() {
		inFeature = false
		featureTag = ""
		featureID = ""
		localID = ""
		refID = ""
		floors = 0
		explicitHeight = 0
		rings = rings[:0]
		inExterior = false
		inInterior = false
		inLinearRing = false
		captureText = false
		captureTag = ""
		textBuf.Reset()
		isNil = false
	}

	for {
		tokenCount++
		if tokenCount&0x3fff == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}

		tok, err := dec.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}

		switch el := tok.(type) {
		case xml.StartElement:
			name := el.Name.Local
			if !inFeature && (name == "BuildingPart" || name == "Building") {
				resetFeature()
				inFeature = true
				featureTag = name
				for _, attr := range el.Attr {
					if attr.Name.Local == "id" {
						featureID = strings.TrimSpace(attr.Value)
						break
					}
				}
				continue
			}
			if !inFeature {
				continue
			}
			switch name {
			case "exterior":
				inExterior = true
			case "interior":
				inInterior = true
			case "LinearRing":
				inLinearRing = true
			case "posList":
				if inExterior && !inInterior && inLinearRing {
					captureText = true
					captureTag = "posList"
					textBuf.Reset()
				}
			case "numberOfFloorsAboveGround", "heightAboveGround", "valueOfElevation", "elevation", "localId", "reference":
				captureText = true
				captureTag = name
				textBuf.Reset()
				isNil = false
				for _, attr := range el.Attr {
					if attr.Name.Local == "nil" && strings.EqualFold(strings.TrimSpace(attr.Value), "true") {
						isNil = true
						break
					}
				}
			}

		case xml.CharData:
			if captureText {
				textBuf.Write(el)
			}

		case xml.EndElement:
			if !inFeature {
				continue
			}
			name := el.Name.Local
			if captureText && name == captureTag {
				val := strings.TrimSpace(textBuf.String())
				switch captureTag {
				case "posList":
					if ring := parsePosList25830ToWGS84(val); len(ring) >= 4 {
						rings = append(rings, ring)
					}
				case "numberOfFloorsAboveGround":
					if !isNil && val != "" {
						if v, pErr := strconv.Atoi(val); pErr == nil && v > 0 {
							floors = v
						}
					}
				case "heightAboveGround", "valueOfElevation", "elevation":
					if !isNil && val != "" {
						if v, pErr := strconv.ParseFloat(val, 64); pErr == nil && v > explicitHeight {
							explicitHeight = v
						}
					}
				case "localId":
					if localID == "" && val != "" {
						localID = val
					}
				case "reference":
					if refID == "" && val != "" {
						refID = val
					}
				}
				captureText = false
				captureTag = ""
				textBuf.Reset()
			}

			switch name {
			case "exterior":
				inExterior = false
			case "interior":
				inInterior = false
			case "LinearRing":
				inLinearRing = false
			}

			if name == featureTag {
				id := featureID
				if id == "" {
					id = localID
				}
				if id == "" {
					id = refID
				}
				id = strings.TrimPrefix(id, "ES.SDGC.BU.")
				id = strings.TrimSpace(id)
				if len(rings) > 0 {
					addFeature(id, floors, explicitHeight, rings)
				}
				resetFeature()
			}
		}
	}
}

func parsePosList25830ToWGS84(raw string) [][2]float64 {
	fields := strings.Fields(raw)
	if len(fields) < 6 {
		return nil
	}
	pairCount := len(fields) / 2
	ring := make([][2]float64, 0, pairCount+1)
	for i := 0; i+1 < len(fields); i += 2 {
		x, err1 := strconv.ParseFloat(fields[i], 64)
		y, err2 := strconv.ParseFloat(fields[i+1], 64)
		if err1 != nil || err2 != nil {
			continue
		}
		lon, lat := EPSG25830ToWGS84(x, y)
		if math.IsNaN(lon) || math.IsNaN(lat) || lon < -180 || lon > 180 || lat < -90 || lat > 90 {
			continue
		}
		ring = append(ring, [2]float64{roundCoord(lon), roundCoord(lat)})
	}
	if len(ring) < 3 {
		return nil
	}
	first := ring[0]
	last := ring[len(ring)-1]
	if first[0] != last[0] || first[1] != last[1] {
		ring = append(ring, first)
	}
	if len(ring) < 4 {
		return nil
	}
	return ring
}
