package tests

import (
	"bufio"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// cdpEvent represents an asynchronous Chrome DevTools Protocol event.
type cdpEvent struct {
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

type cdpResponse struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result,omitempty"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error,omitempty"`
}

// pureGoWSConn implements a minimal RFC 6455 WebSocket client using only Go stdlib.
type pureGoWSConn struct {
	conn net.Conn
	br   *bufio.Reader
	mu   sync.Mutex
}

func dialWebSocket(rawURL string, timeout time.Duration) (*pureGoWSConn, error) {
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	host := u.Host
	if !strings.Contains(host, ":") {
		host += ":80"
	}
	conn, err := net.DialTimeout("tcp", host, timeout)
	if err != nil {
		return nil, err
	}

	var keyBytes [16]byte
	if _, err := rand.Read(keyBytes[:]); err != nil {
		_ = conn.Close()
		return nil, err
	}
	wsKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	path := u.RequestURI()
	if path == "" {
		path = "/"
	}
	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Key: %s\r\nSec-WebSocket-Version: 13\r\n\r\n",
		path, u.Host, wsKey,
	)
	if _, err := io.WriteString(conn, req); err != nil {
		_ = conn.Close()
		return nil, err
	}

	br := bufio.NewReader(conn)
	resp, err := http.ReadResponse(br, &http.Request{Method: http.MethodGet})
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusSwitchingProtocols {
		_ = conn.Close()
		return nil, fmt.Errorf("websocket handshake status %d", resp.StatusCode)
	}

	sum := sha1.Sum([]byte(wsKey + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	expectedAccept := base64.StdEncoding.EncodeToString(sum[:])
	if got := resp.Header.Get("Sec-WebSocket-Accept"); got != expectedAccept {
		_ = conn.Close()
		return nil, fmt.Errorf("invalid Sec-WebSocket-Accept: got %q want %q", got, expectedAccept)
	}

	return &pureGoWSConn{conn: conn, br: br}, nil
}

func (w *pureGoWSConn) Close() error {
	return w.conn.Close()
}

func (w *pureGoWSConn) writeFrame(opcode byte, payload []byte) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	var header [14]byte
	header[0] = 0x80 | (opcode & 0x0F)
	n := len(payload)
	idx := 2
	switch {
	case n <= 125:
		header[1] = 0x80 | byte(n)
	case n <= 65535:
		header[1] = 0x80 | 126
		binary.BigEndian.PutUint16(header[2:4], uint16(n))
		idx = 4
	default:
		header[1] = 0x80 | 127
		binary.BigEndian.PutUint64(header[2:10], uint64(n))
		idx = 10
	}

	var mask [4]byte
	if _, err := rand.Read(mask[:]); err != nil {
		return err
	}
	copy(header[idx:idx+4], mask[:])
	idx += 4

	masked := make([]byte, n)
	for i := 0; i < n; i++ {
		masked[i] = payload[i] ^ mask[i%4]
	}

	if _, err := w.conn.Write(header[:idx]); err != nil {
		return err
	}
	if n > 0 {
		if _, err := w.conn.Write(masked); err != nil {
			return err
		}
	}
	return nil
}

func (w *pureGoWSConn) WriteText(msg []byte) error {
	return w.writeFrame(0x1, msg)
}

func (w *pureGoWSConn) ReadText() ([]byte, error) {
	var msgBuf []byte
	var currentOpcode byte

	for {
		var hdr [2]byte
		if _, err := io.ReadFull(w.br, hdr[:]); err != nil {
			return nil, err
		}
		fin := (hdr[0] & 0x80) != 0
		opcode := hdr[0] & 0x0F
		masked := (hdr[1] & 0x80) != 0
		length := uint64(hdr[1] & 0x7F)

		switch length {
		case 126:
			var ext [2]byte
			if _, err := io.ReadFull(w.br, ext[:]); err != nil {
				return nil, err
			}
			length = uint64(binary.BigEndian.Uint16(ext[:]))
		case 127:
			var ext [8]byte
			if _, err := io.ReadFull(w.br, ext[:]); err != nil {
				return nil, err
			}
			length = binary.BigEndian.Uint64(ext[:])
		}

		var mask [4]byte
		if masked {
			if _, err := io.ReadFull(w.br, mask[:]); err != nil {
				return nil, err
			}
		}

		if length > 32*1024*1024 {
			return nil, fmt.Errorf("websocket frame too large: %d", length)
		}
		payload := make([]byte, length)
		if _, err := io.ReadFull(w.br, payload); err != nil {
			return nil, err
		}
		if masked {
			for i := range payload {
				payload[i] ^= mask[i%4]
			}
		}

		switch opcode {
		case 0x8: // Close
			_ = w.writeFrame(0x8, nil)
			return nil, io.EOF
		case 0x9: // Ping
			_ = w.writeFrame(0xA, payload)
			continue
		case 0xA: // Pong
			continue
		case 0x0: // Continuation
			msgBuf = append(msgBuf, payload...)
		case 0x1, 0x2:
			currentOpcode = opcode
			msgBuf = append([]byte(nil), payload...)
		}

		if fin && (currentOpcode == 0x1 || opcode == 0x1) {
			return msgBuf, nil
		}
	}
}

// headlessChromeSession drives /usr/bin/google-chrome over pure-Go CDP.
type headlessChromeSession struct {
	cmd     *exec.Cmd
	ws      *pureGoWSConn
	nextID  int64
	mu      sync.Mutex
	pending map[int64]chan cdpResponse

	eventsMu sync.Mutex
	events   []cdpEvent
	closed   chan struct{}
}

func startHeadlessChrome(chromePath string, userDataDir string) (*headlessChromeSession, error) {
	if _, err := os.Stat(chromePath); err != nil {
		return nil, fmt.Errorf("chrome binary not found at %s: %w", chromePath, err)
	}
	port, err := pickFreePort()
	if err != nil {
		return nil, err
	}

	args := []string{
		"--headless=new",
		"--no-sandbox",
		"--disable-dev-shm-usage",
		"--disable-background-networking",
		"--no-first-run",
		"--no-default-browser-check",
		"--enable-webgl",
		"--use-gl=angle",
		"--use-angle=swiftshader",
		"--ignore-gpu-blocklist",
		"--window-size=1440,900",
		fmt.Sprintf("--remote-debugging-port=%d", port),
		fmt.Sprintf("--user-data-dir=%s", userDataDir),
		"about:blank",
	}

	cmd := exec.Command(chromePath, args...)
	var stderrBuf strings.Builder
	cmd.Stderr = &stderrBuf
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start chrome: %w", err)
	}

	wsURL, err := waitForChromeTargetWS(port, 15*time.Second)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("chrome devtools target unavailable (%w); stderr: %s", err, stderrBuf.String())
	}

	ws, err := dialWebSocket(wsURL, 10*time.Second)
	if err != nil {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		return nil, fmt.Errorf("dial chrome cdp websocket: %w", err)
	}

	sess := &headlessChromeSession{
		cmd:     cmd,
		ws:      ws,
		pending: make(map[int64]chan cdpResponse),
		closed:  make(chan struct{}),
	}
	go sess.readLoop()
	return sess, nil
}

func waitForChromeTargetWS(port int, timeout time.Duration) (string, error) {
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}
	listURL := fmt.Sprintf("http://127.0.0.1:%d/json/list", port)
	verURL := fmt.Sprintf("http://127.0.0.1:%d/json/version", port)

	for time.Now().Before(deadline) {
		if resp, err := client.Get(verURL); err == nil {
			_ = resp.Body.Close()
		}
		resp, err := client.Get(listURL)
		if err == nil {
			body, _ := io.ReadAll(resp.Body)
			_ = resp.Body.Close()
			var targets []struct {
				Type                 string `json:"type"`
				URL                  string `json:"url"`
				WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
			}
			if json.Unmarshal(body, &targets) == nil {
				for _, t := range targets {
					if t.Type == "page" && t.WebSocketDebuggerURL != "" {
						return t.WebSocketDebuggerURL, nil
					}
				}
			}
		}
		time.Sleep(150 * time.Millisecond)
	}
	return "", errors.New("timed out waiting for Chrome DevTools /json/list page target")
}

func (s *headlessChromeSession) readLoop() {
	defer close(s.closed)
	for {
		raw, err := s.ws.ReadText()
		if err != nil {
			return
		}
		var probe struct {
			ID     *int64 `json:"id"`
			Method string `json:"method"`
		}
		if json.Unmarshal(raw, &probe) != nil {
			continue
		}
		if probe.ID != nil {
			var resp cdpResponse
			if json.Unmarshal(raw, &resp) == nil {
				s.mu.Lock()
				ch := s.pending[*probe.ID]
				delete(s.pending, *probe.ID)
				s.mu.Unlock()
				if ch != nil {
					ch <- resp
				}
			}
			continue
		}
		if probe.Method != "" {
			var ev cdpEvent
			if json.Unmarshal(raw, &ev) == nil {
				s.eventsMu.Lock()
				s.events = append(s.events, ev)
				s.eventsMu.Unlock()
			}
		}
	}
}

func (s *headlessChromeSession) Call(method string, params any, timeout time.Duration) (json.RawMessage, error) {
	s.mu.Lock()
	s.nextID++
	id := s.nextID
	ch := make(chan cdpResponse, 1)
	s.pending[id] = ch
	s.mu.Unlock()

	reqObj := map[string]any{
		"id":     id,
		"method": method,
	}
	if params != nil {
		reqObj["params"] = params
	}
	payload, err := json.Marshal(reqObj)
	if err != nil {
		return nil, err
	}
	if err := s.ws.WriteText(payload); err != nil {
		return nil, err
	}

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case resp := <-ch:
		if resp.Error != nil {
			return nil, fmt.Errorf("cdp %s error %d: %s", method, resp.Error.Code, resp.Error.Message)
		}
		return resp.Result, nil
	case <-timer.C:
		s.mu.Lock()
		delete(s.pending, id)
		s.mu.Unlock()
		return nil, fmt.Errorf("cdp %s timed out after %s", method, timeout)
	case <-s.closed:
		return nil, fmt.Errorf("cdp connection closed during %s", method)
	}
}

func (s *headlessChromeSession) Eval(expr string, timeout time.Duration, out any) error {
	res, err := s.Call("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"awaitPromise":  true,
		"returnByValue": true,
	}, timeout)
	if err != nil {
		return err
	}
	var env struct {
		Result struct {
			Type        string          `json:"type"`
			Value       json.RawMessage `json:"value"`
			Description string          `json:"description"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text      string `json:"text"`
			Exception struct {
				Description string `json:"description"`
			} `json:"exception"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(res, &env); err != nil {
		return err
	}
	if env.ExceptionDetails != nil {
		return fmt.Errorf("js eval exception: %s (%s)", env.ExceptionDetails.Text, env.ExceptionDetails.Exception.Description)
	}
	if out != nil && len(env.Result.Value) > 0 {
		if err := json.Unmarshal(env.Result.Value, out); err != nil {
			return fmt.Errorf("unmarshal eval result (%s): %w", string(env.Result.Value), err)
		}
	}
	return nil
}

func (s *headlessChromeSession) SnapshotConsoleAndPageErrors() (consoleErrors []string, pageExceptions []string) {
	s.eventsMu.Lock()
	events := append([]cdpEvent(nil), s.events...)
	s.eventsMu.Unlock()

	for _, ev := range events {
		switch ev.Method {
		case "Runtime.consoleAPICalled":
			var p struct {
				Type string `json:"type"`
				Args []struct {
					Value       any    `json:"value"`
					Description string `json:"description"`
				} `json:"args"`
			}
			if json.Unmarshal(ev.Params, &p) == nil && p.Type == "error" {
				var parts []string
				for _, a := range p.Args {
					if a.Description != "" {
						parts = append(parts, a.Description)
					} else if a.Value != nil {
						parts = append(parts, fmt.Sprint(a.Value))
					}
				}
				consoleErrors = append(consoleErrors, strings.Join(parts, " "))
			}
		case "Runtime.exceptionThrown":
			var p struct {
				ExceptionDetails struct {
					Text      string `json:"text"`
					Exception struct {
						Description string `json:"description"`
					} `json:"exception"`
				} `json:"exceptionDetails"`
			}
			if json.Unmarshal(ev.Params, &p) == nil {
				pageExceptions = append(pageExceptions, strings.TrimSpace(p.ExceptionDetails.Text+" "+p.ExceptionDetails.Exception.Description))
			}
		case "Log.entryAdded":
			var p struct {
				Entry struct {
					Source string `json:"source"`
					Level  string `json:"level"`
					Text   string `json:"text"`
					URL    string `json:"url"`
				} `json:"entry"`
			}
			if json.Unmarshal(ev.Params, &p) == nil && p.Entry.Level == "error" {
				consoleErrors = append(consoleErrors, fmt.Sprintf("[%s] %s (%s)", p.Entry.Source, p.Entry.Text, p.Entry.URL))
			}
		}
	}
	return consoleErrors, pageExceptions
}

func (s *headlessChromeSession) Close() {
	if s.ws != nil {
		_ = s.ws.Close()
	}
	if s.cmd != nil && s.cmd.Process != nil {
		_ = s.cmd.Process.Kill()
		_ = s.cmd.Wait()
	}
}

func pickFreePort() (int, error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer ln.Close()
	return ln.Addr().(*net.TCPAddr).Port, nil
}

func chromeBinaryPath() string {
	if p := os.Getenv("MADRIDBUS_CHROME_BIN"); p != "" {
		return p
	}
	return filepath.Clean("/usr/bin/google-chrome")
}
