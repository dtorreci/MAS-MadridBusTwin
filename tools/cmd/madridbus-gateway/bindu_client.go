package main

import (
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"madridbus-tools/pkg/bindumqtt"
)

const LockedWhatsAppRecipient = "[Phone-here]"

// BinduBackend abstracts Bindu's official MQTT ingress (bindu/in), request-reply, and read-only SQL API (/api/v1/messages/sql).
type BinduBackend interface {
	PublishBatch(envelopes []map[string]any) (int, error)
	QuerySQL(sql string) ([]map[string]any, error)
	RequestReply(replyTopic string, envelope map[string]any, correlationID string, timeout time.Duration) (map[string]any, error)
}

// UnavailableBinduBackend is used when BINDU_AUTH_USER/BINDU_AUTH_PASS are not configured
// (e.g., offline dev or isolated unit smoke tests). It reports SQL/MQTT unavailability honestly.
type UnavailableBinduBackend struct {
	Reason string
}

func (u *UnavailableBinduBackend) PublishBatch(_ []map[string]any) (int, error) {
	return 0, fmt.Errorf("bindu backend unavailable: %s", u.Reason)
}

func (u *UnavailableBinduBackend) QuerySQL(_ string) ([]map[string]any, error) {
	return nil, fmt.Errorf("bindu backend unavailable: %s", u.Reason)
}

func (u *UnavailableBinduBackend) RequestReply(_ string, _ map[string]any, _ string, _ time.Duration) (map[string]any, error) {
	return nil, fmt.Errorf("bindu backend unavailable: %s", u.Reason)
}

// LiveBinduBackend talks strictly to Bindu's official external integration channels.
type LiveBinduBackend struct {
	MQTTAddr   string
	SQLURL     string
	Username   string
	Password   string
	CAFile     string
	Insecure   bool
	HTTPClient *http.Client
}

// NewLiveBinduBackend builds a configured Bindu integration client.
func NewLiveBinduBackend(mqttAddr, sqlURL, username, password, caFile string, insecure bool) (*LiveBinduBackend, error) {
	tlsCfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		InsecureSkipVerify: insecure, //nolint:gosec // explicit opt-in for local loopback dev
	}
	if caFile != "" {
		pemBytes, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("read Bindu CA file %s: %w", caFile, err)
		}
		pool := x509.NewCertPool()
		if !pool.AppendCertsFromPEM(pemBytes) {
			return nil, fmt.Errorf("invalid PEM in Bindu CA file %s", caFile)
		}
		tlsCfg.RootCAs = pool
		tlsCfg.InsecureSkipVerify = false
	}
	return &LiveBinduBackend{
		MQTTAddr: mqttAddr,
		SQLURL:   strings.TrimRight(sqlURL, "/"),
		Username: username,
		Password: password,
		CAFile:   caFile,
		Insecure: insecure,
		HTTPClient: &http.Client{
			Timeout: 15 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: tlsCfg,
			},
		},
	}, nil
}

// PublishBatch connects over TLS to Bindu's mqtt_integration port and publishes SEPN envelopes to "bindu/in".
func (b *LiveBinduBackend) PublishBatch(envelopes []map[string]any) (int, error) {
	if len(envelopes) == 0 {
		return 0, nil
	}
	cli, err := bindumqtt.Dial(bindumqtt.Config{
		Addr:     b.MQTTAddr,
		Username: b.Username,
		Password: b.Password,
		CAFile:   b.CAFile,
		Insecure: b.Insecure,
		Timeout:  15 * time.Second,
	})
	if err != nil {
		return 0, err
	}
	defer cli.Close()

	published := 0
	for _, env := range envelopes {
		raw, err := json.Marshal(env)
		if err != nil {
			return published, fmt.Errorf("marshal envelope: %w", err)
		}
		if err := cli.PublishQoS1("bindu/in", raw); err != nil {
			return published, fmt.Errorf("publish envelope #%d (%v): %w", published+1, env["$type"], err)
		}
		published++
	}
	return published, nil
}

// RequestReply subscribes to replyTopic over MQTTS, publishes envelope to "bindu/in",
// and waits up to timeout for a correlated reply matching correlationID.
func (b *LiveBinduBackend) RequestReply(replyTopic string, envelope map[string]any, correlationID string, timeout time.Duration) (map[string]any, error) {
	raw, err := json.Marshal(envelope)
	if err != nil {
		return nil, fmt.Errorf("marshal request envelope: %w", err)
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	cli, err := bindumqtt.Dial(bindumqtt.Config{
		Addr:     b.MQTTAddr,
		Username: b.Username,
		Password: b.Password,
		CAFile:   b.CAFile,
		Insecure: b.Insecure,
		Timeout:  timeout,
	})
	if err != nil {
		return nil, err
	}
	defer cli.Close()
	return cli.RequestReply(replyTopic, "bindu/in", raw, correlationID, timeout)
}

// StampBusQueryEnvelope creates a BusQueryRequest envelope correlated via $correlation_id and fields.case_id.
func StampBusQueryEnvelope(binduUser, caseID, lineID, stopID, question string) map[string]any {
	return StampBusQueryEnvelopeWithContext(binduUser, caseID, lineID, stopID, question, "")
}

// StampBusQueryEnvelopeWithContext creates a BusQueryRequest envelope enriched with GTFS/live context_hint.
func StampBusQueryEnvelopeWithContext(binduUser, caseID, lineID, stopID, question, contextHint string) map[string]any {
	if strings.TrimSpace(binduUser) == "" {
		binduUser = "admin"
	}
	fields := map[string]any{
		"case_id":      caseID,
		"line_id":      sanitizeShort(lineID, 24),
		"stop_id":      sanitizeShort(stopID, 24),
		"question":     sanitizeShort(question, 400),
		"context_hint": sanitizeShort(contextHint, 900),
	}
	return map[string]any{
		"$type":           "BusQueryRequest",
		"$group":          "mesh",
		"$producer":       "madridbus-gateway",
		"$user":           binduUser,
		"$when":           time.Now().UTC().Format(time.RFC3339),
		"$correlation_id": caseID,
		"fields":          fields,
	}
}

// QuerySQL executes a strictly read-only SQL query via Bindu's official POST /api/v1/messages/sql endpoint.
func (b *LiveBinduBackend) QuerySQL(sqlQuery string) ([]map[string]any, error) {
	bodyBytes, err := json.Marshal(map[string]string{"sql": sqlQuery})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequest(http.MethodPost, b.SQLURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if b.Username != "" {
		req.SetBasicAuth(b.Username, b.Password)
	}

	resp, err := b.HTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("query Bindu SQL API: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Bindu SQL API HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var parsed struct {
		Status  string `json:"status"`
		Error   string `json:"error"`
		Details struct {
			Columns []string `json:"columns"`
			Rows    []any    `json:"rows"`
		} `json:"details"`
		Columns []string `json:"columns"`
		Rows    []any    `json:"rows"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, fmt.Errorf("decode Bindu SQL response: %w", err)
	}
	if parsed.Error != "" {
		return nil, fmt.Errorf("Bindu SQL error: %s", parsed.Error)
	}

	cols := parsed.Details.Columns
	rows := parsed.Details.Rows
	if len(rows) == 0 && len(parsed.Rows) > 0 {
		cols = parsed.Columns
		rows = parsed.Rows
	}

	out := make([]map[string]any, 0, len(rows))
	for _, r := range rows {
		switch tv := r.(type) {
		case map[string]any:
			out = append(out, tv)
		case []any:
			m := make(map[string]any, len(cols))
			for i, col := range cols {
				if i < len(tv) {
					m[col] = tv[i]
				}
			}
			out = append(out, m)
		}
	}
	return out, nil
}

// StampTestAlertEnvelope creates a TransitAlertEvent envelope (alert_type: TEST_ALERT,
// severity: WARNING, notify_whatsapp: true) for bindu/in. Target phone number is NEVER
// configurable here; Bindu's CEL reactor locks WhatsApp delivery strictly to [Phone-here].
func StampTestAlertEnvelope(binduUser, lineID, stopID, title, description string) map[string]any {
	lineID = sanitizeShort(lineID, 24)
	if lineID == "" {
		lineID = "1"
	}
	stopID = sanitizeShort(stopID, 24)
	if stopID == "" {
		stopID = "72"
	}
	title = sanitizeShort(title, 120)
	if title == "" {
		title = fmt.Sprintf("MadridBusTwin Test Alert · Line %s Stop %s", lineID, stopID)
	}
	description = sanitizeShort(description, 280)
	if description == "" {
		description = fmt.Sprintf("Operator test WhatsApp alert for EMT line %s at stop %s (locked recipient %s).", lineID, stopID, LockedWhatsAppRecipient)
	}
	now := time.Now().UTC().Format(time.RFC3339)
	alertID := fmt.Sprintf("test-%s-%s-%d", lineID, stopID, time.Now().Unix())
	return map[string]any{
		"$type":     "TransitAlertEvent",
		"$version":  "1.0.0",
		"$group":    "madridbus-twin",
		"$producer": lineID + ":" + stopID + ":TEST_ALERT",
		"$user":     binduUser,
		"$when":     now,
		"$where":    map[string]any{"locagram": "/madrid/emt/" + lineID + "/" + stopID},
		"fields": map[string]any{
			"alert_id":        alertID,
			"line_id":         lineID,
			"stop_id":         stopID,
			"severity":        "WARNING",
			"alert_type":      "TEST_ALERT",
			"title":           title,
			"description":     description,
			"notify_whatsapp": true,
			"created_at":      now,
		},
	}
}

// StampFocusPollEnvelope builds an ephemeral TransitPollTrigger@1.0.0 envelope (persist: false)
// asking bindu-madridbus-plugin to focus live EMT polling on key stops along lineID.
func StampFocusPollEnvelope(binduUser, lineID string, stopIDs []string) map[string]any {
	cleanLine := sanitizeShort(lineID, 24)
	cleanStops := make([]string, 0, len(stopIDs))
	for _, s := range stopIDs {
		if cs := sanitizeShort(s, 16); cs != "" {
			cleanStops = append(cleanStops, cs)
		}
		if len(cleanStops) >= 6 {
			break
		}
	}
	now := time.Now().UTC().Format(time.RFC3339)
	return map[string]any{
		"$type":     "TransitPollTrigger",
		"$version":  "1.0.0",
		"$group":    "madridbus-twin",
		"$producer": "madridbus-gw-focus",
		"$user":     binduUser,
		"$when":     now,
		"fields": map[string]any{
			"poll_id":      fmt.Sprintf("focus-%s-%d", cleanLine, time.Now().Unix()),
			"line_ids_csv": cleanLine,
			"stop_ids_csv": strings.Join(cleanStops, ","),
			"use_live_api": true,
		},
	}
}

func sanitizeShort(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		if r < 0x20 || r == 0x7f {
			b.WriteByte(' ')
			continue
		}
		b.WriteRune(r)
		if b.Len() >= maxLen {
			break
		}
	}
	return strings.TrimSpace(b.String())
}
