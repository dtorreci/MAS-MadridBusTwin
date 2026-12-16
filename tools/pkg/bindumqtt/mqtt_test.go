package bindumqtt

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/binary"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func generateTestCert(t *testing.T, dir string) (certFile, keyFile string) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "127.0.0.1"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
		KeyUsage:     x509.KeyUsageKeyEncipherment | x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		IPAddresses:  []net.IP{net.ParseIP("127.0.0.1")},
		IsCA:         true,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &priv.PublicKey, priv)
	if err != nil {
		t.Fatal(err)
	}
	certFile = filepath.Join(dir, "ca.crt")
	if err := os.WriteFile(certFile, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	keyBytes, err := x509.MarshalECPrivateKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	keyFile = filepath.Join(dir, "ca.key")
	if err := os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyBytes}), 0600); err != nil {
		t.Fatal(err)
	}
	return certFile, keyFile
}

func TestDialAndPublishQoS1(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := generateTestCert(t, dir)
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	gotTopic := make(chan string, 1)
	gotPayload := make(chan string, 1)

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)

		// Read CONNECT
		hdr, err := r.ReadByte()
		if err != nil || hdr>>4 != 1 {
			return
		}
		rem, err := readRemainingLength(r)
		if err != nil {
			return
		}
		buf := make([]byte, rem)
		if _, err := io.ReadFull(r, buf); err != nil {
			return
		}
		// Send CONNACK (accepted)
		_, _ = conn.Write([]byte{0x20, 0x02, 0x00, 0x00})

		// Read PUBLISH
		hdr, err = r.ReadByte()
		if err != nil || hdr>>4 != 3 {
			return
		}
		rem, err = readRemainingLength(r)
		if err != nil {
			return
		}
		buf = make([]byte, rem)
		if _, err := io.ReadFull(r, buf); err != nil {
			return
		}
		tLen := int(binary.BigEndian.Uint16(buf[:2]))
		topic := string(buf[2 : 2+tLen])
		pktID := binary.BigEndian.Uint16(buf[2+tLen : 4+tLen])
		payload := string(buf[4+tLen:])

		gotTopic <- topic
		gotPayload <- payload

		// Send PUBACK
		_, _ = conn.Write([]byte{0x40, 0x02, byte(pktID >> 8), byte(pktID)})
	}()

	cli, err := Dial(Config{
		Addr:     ln.Addr().String(),
		Username: "madridbus-gw",
		Password: "secret",
		CAFile:   certFile,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	defer cli.Close()

	want := `{"$type":"TransitAlertEvent"}`
	if err := cli.PublishQoS1("bindu/in", []byte(want)); err != nil {
		t.Fatalf("PublishQoS1 failed: %v", err)
	}

	if tp := <-gotTopic; tp != "bindu/in" {
		t.Fatalf("topic = %q, want bindu/in", tp)
	}
	if pl := <-gotPayload; pl != want {
		t.Fatalf("payload = %q, want %q", pl, want)
	}
}

func TestRequestReplyMatchesCorrelationID(t *testing.T) {
	dir := t.TempDir()
	certFile, keyFile := generateTestCert(t, dir)
	cert, err := tls.LoadX509KeyPair(certFile, keyFile)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := tls.Listen("tcp", "127.0.0.1:0", &tls.Config{
		Certificates: []tls.Certificate{cert},
		MinVersion:   tls.VersionTLS12,
	})
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()

	gotSubTopic := make(chan string, 1)
	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		r := bufio.NewReader(conn)

		// 1. CONNECT -> CONNACK
		hdr, err := r.ReadByte()
		if err != nil || hdr>>4 != 1 {
			return
		}
		rem, _ := readRemainingLength(r)
		_, _ = io.ReadFull(r, make([]byte, rem))
		_, _ = conn.Write([]byte{0x20, 0x02, 0x00, 0x00})

		// 2. SUBSCRIBE -> SUBACK
		hdr, err = r.ReadByte()
		if err != nil || hdr>>4 != 8 {
			return
		}
		rem, _ = readRemainingLength(r)
		subBuf := make([]byte, rem)
		_, _ = io.ReadFull(r, subBuf)
		subID := binary.BigEndian.Uint16(subBuf[:2])
		tLen := int(binary.BigEndian.Uint16(subBuf[2:4]))
		gotSubTopic <- string(subBuf[4 : 4+tLen])
		_, _ = conn.Write([]byte{0x90, 0x03, byte(subID >> 8), byte(subID), 0x01})

		// 3. PUBLISH (request) -> PUBACK
		hdr, err = r.ReadByte()
		if err != nil || hdr>>4 != 3 {
			return
		}
		rem, _ = readRemainingLength(r)
		pubBuf := make([]byte, rem)
		_, _ = io.ReadFull(r, pubBuf)
		ptLen := int(binary.BigEndian.Uint16(pubBuf[:2]))
		pubID := binary.BigEndian.Uint16(pubBuf[2+ptLen : 4+ptLen])
		_, _ = conn.Write([]byte{0x40, 0x02, byte(pubID >> 8), byte(pubID)})

		// 4. Send unrelated PUBLISH first, then matching PUBLISH
		sendServerPublish := func(topic, payload string, id uint16) {
			var body []byte
			body = append(body, byte(len(topic)>>8), byte(len(topic)))
			body = append(body, []byte(topic)...)
			body = append(body, byte(id>>8), byte(id))
			body = append(body, []byte(payload)...)
			var pkt []byte
			pkt = append(pkt, 0x32)
			n := len(body)
			for {
				enc := byte(n % 128)
				n /= 128
				if n > 0 {
					enc |= 0x80
				}
				pkt = append(pkt, enc)
				if n == 0 {
					break
				}
			}
			pkt = append(pkt, body...)
			_, _ = conn.Write(pkt)
		}
		sendServerPublish("BusQueryReply/mesh/root", `{"$type":"BusQueryReply","$correlation_id":"other-case","fields":{"case_id":"other-case","answer_es":"ignore"}}`, 10)
		sendServerPublish("BusQueryReply/mesh/root", `{"$type":"BusQueryReply","$correlation_id":"case-123","fields":{"case_id":"case-123","answer_es":"Linea 27 sin incidencias."}}`, 11)
	}()

	cli, err := Dial(Config{
		Addr:     ln.Addr().String(),
		Username: "madridbus-gw",
		Password: "secret",
		CAFile:   certFile,
		Timeout:  5 * time.Second,
	})
	if err != nil {
		t.Fatalf("Dial failed: %v", err)
	}
	defer cli.Close()

	req := `{"$type":"BusQueryRequest","$correlation_id":"case-123","fields":{"case_id":"case-123","question":"Estado L27?"}}`
	env, err := cli.RequestReply("BusQueryReply/+/+", "bindu/in", []byte(req), "case-123", 3*time.Second)
	if err != nil {
		t.Fatalf("RequestReply failed: %v", err)
	}
	if sub := <-gotSubTopic; sub != "BusQueryReply/+/+" {
		t.Fatalf("subscribed topic = %q, want BusQueryReply/+/+", sub)
	}
	fields, _ := env["fields"].(map[string]any)
	if got, _ := fields["answer_es"].(string); got != "Linea 27 sin incidencias." {
		t.Fatalf("answer_es = %q, want Linea 27 sin incidencias.", got)
	}
}
