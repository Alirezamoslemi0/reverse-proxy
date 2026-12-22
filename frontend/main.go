package main

import (
	"fmt"
	"html/template"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
)

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func main() {
	port := env("PORT", "3000")
	name := env("NAME", "Frontend 1")
	color := env("COLOR", "#4f8ef7")
	prefix := strings.TrimRight(env("PREFIX", "/website"), "/")
	backend := env("BACKEND_URL", "") // empty = no backend (e.g. meow server)
	hostname, _ := os.Hostname()

	mux := http.NewServeMux()

	// Main page: different name + color per instance, so you can tell them apart.
	page := func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Served-By", name)
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := pageTemplate.Execute(w, map[string]string{
			"Name": name, "Color": color, "Hostname": hostname,
			"Path": r.URL.Path, "Prefix": prefix,
		}); err != nil {
			log.Printf("render page: %v", err)
		}
	}
	if prefix != "" {
		mux.HandleFunc(prefix, page)
	}
	mux.HandleFunc(prefix+"/", page)

	// Test 4 (request direction): show the headers that actually reached the frontend.
	mux.HandleFunc(prefix+"/headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintf(w, "Served by: %s\nMethod: %s\nHost: %s\nRemoteAddr: %s\n\nHeaders:\n",
			name, r.Method, r.Host, r.RemoteAddr)
		for k, v := range r.Header {
			fmt.Fprintf(w, "%s: %s\n", k, strings.Join(v, ", "))
		}
	})

	// Test 4 (response direction): frontend sends Connection: Test-X and Test-X.
	// The proxy must remove both before the client sees them.
	mux.HandleFunc(prefix+"/response-headers", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Connection", "Test-X")
		w.Header().Set("Test-X", "response")
		w.Header().Set("X-Served-By", name)
		fmt.Fprintln(w, "Check my response headers with: curl -i")
	})

	// Test 3: POST body goes to the shared backend, and the reply comes back.
	mux.HandleFunc(prefix+"/api/echo", func(w http.ResponseWriter, r *http.Request) {
		if backend == "" {
			http.Error(w, "no backend configured", http.StatusNotImplemented)
			return
		}
		resp, err := http.Post(backend+"/api/echo", r.Header.Get("Content-Type"), r.Body)
		if err != nil {
			http.Error(w, "backend error: "+err.Error(), http.StatusBadGateway)
			return
		}
		defer resp.Body.Close()
		w.Header().Set("X-Served-By", name)
		w.WriteHeader(resp.StatusCode)
		io.Copy(w, resp.Body)
		fmt.Fprintln(w, "Hello! The frontend successfully communicated with the backend.")
	})

	log.Printf("%s listening on :%s with prefix %s", name, port, prefix)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}

var pageTemplate = template.Must(template.New("frontend").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <title>{{.Name}}</title>
  <style>
    * { box-sizing: border-box; }
    body { margin: 0; padding: 32px 16px; font: 16px/1.5 system-ui, sans-serif; background: {{.Color}}; color: #172033; }
    main { max-width: 760px; margin: auto; background: #fff; padding: clamp(20px, 5vw, 40px); border-radius: 16px; box-shadow: 0 12px 40px #0002; }
    h1 { margin: 0 0 12px; font-size: 32px; }
    h2 { margin: 24px 0 12px; font-size: 20px; }
    .details { font-size: 14px; color: #475569; overflow-wrap: anywhere; }
    .details p { margin: 4px 0; }
    label { display: block; margin-bottom: 6px; font-size: 14px; font-weight: 600; }
    input { width: 100%; padding: 11px; border: 1px solid #cbd5e1; border-radius: 8px; font: inherit; margin-bottom: 12px; }
    .buttons { display: grid; grid-template-columns: repeat(auto-fit, minmax(210px, 1fr)); gap: 10px; }
    button { padding: 12px 16px; border: 1px solid #cbd5e1; border-radius: 8px; background: #f8fafc; color: #172033; text-align: left; font: inherit; font-weight: 600; cursor: pointer; }
    button:hover { background: #e2e8f0; }
    button:disabled { cursor: wait; opacity: .6; }
    .primary { background: #172033; color: white; border-color: #172033; }
    .primary:hover { background: #334155; }
    pre { min-height: 130px; margin: 0; padding: 16px; border-radius: 8px; background: #111827; color: #e2e8f0; white-space: pre-wrap; overflow-wrap: anywhere; font-size: 13px; }
  </style>
</head>
<body data-prefix="{{.Prefix}}">
  <main>
    <h1>{{.Name}}</h1>
    <div class="details">
      <p>Container: {{.Hostname}}</p>
      <p>Path requested: {{.Path}}</p>
    </div>

    <h2>Backend</h2>
    <label for="message">Message to send</label>
    <input id="message" type="text" value="Hello from the frontend!">
    <button class="primary" id="echo" type="button">Test Backend (POST)</button>

    <h2>Reverse proxy</h2>
    <div class="buttons">
      <button id="request-headers" type="button">Test Request Headers</button>
      <button id="response-headers" type="button">Test Response Headers</button>
      <button id="load-balance" type="button">Test Load Balancing</button>
    </div>

    <h2>Test results</h2>
    <pre id="result" role="status" aria-live="polite">Select a test to see the result.</pre>
  </main>
  <script>
    const prefix = document.body.dataset.prefix;
    const result = document.getElementById('result');
    const buttons = document.querySelectorAll('button');

    async function runTest(test) {
      buttons.forEach(button => button.disabled = true);
      result.textContent = 'Running test...';
      try {
        result.textContent = await test();
      } catch (error) {
        result.textContent = 'Test failed: ' + error.message;
      } finally {
        buttons.forEach(button => button.disabled = false);
      }
    }

    document.getElementById('echo').onclick = () => runTest(async () => {
      const message = document.getElementById('message').value;
      const response = await fetch(prefix + '/api/echo', {
        method: 'POST',
        headers: { 'Content-Type': 'text/plain; charset=utf-8' },
        body: message
      });
      const body = await response.text();
      const expected = message + 'Hello! The frontend successfully communicated with the backend.\n';
      const passed = response.ok && body === expected;
      return (passed ? 'PASS: Backend echoed the message.' : 'FAIL: Unexpected backend response.')
        + '\nHTTP ' + response.status
        + '\nSent: ' + message
        + '\n\nResponse:\n' + body;
    });

    document.getElementById('request-headers').onclick = () => runTest(async () => {
      const response = await fetch(prefix + '/headers', {
        cache: 'no-store',
        headers: { 'X-Proxy-Test': 'request' }
      });
      const body = await response.text();
      const forwarded = response.ok && /^X-Proxy-Test: request$/mi.test(body);
      const verdict = forwarded ? 'PASS: Test request header reached the frontend.'
        : 'FAIL: Test request header was not received.';
      return verdict + '\nHTTP ' + response.status + '\n\n' + body;
    });

    document.getElementById('response-headers').onclick = () => runTest(async () => {
      const response = await fetch(prefix + '/response-headers', { cache: 'no-store' });
      const body = await response.text();
      const connection = response.headers.get('Connection') || '';
      const leaked = response.headers.has('Test-X')
        || connection.split(',').some(value => value.trim().toLowerCase() === 'test-x');
      const headers = Array.from(response.headers, ([key, value]) => key + ': ' + value);
      const verdict = !response.ok || body.trim() !== 'Check my response headers with: curl -i'
        ? 'FAIL: Unexpected frontend response.'
        : leaked ? 'FAIL: Hop-by-hop test header reached the browser.'
        : 'PASS: Hop-by-hop test headers absent from the browser response.';
      return verdict + '\nHTTP ' + response.status + '\n\n' + headers.join('\n');
    });

    document.getElementById('load-balance').onclick = () => runTest(async () => {
      const counts = new Map();
      const requests = [];
      for (let i = 1; i <= 6; i++) {
        const response = await fetch(prefix + '/?test=' + Date.now() + '-' + i, { cache: 'no-store' });
        await response.text();
        if (!response.ok) throw new Error('Request ' + i + ' returned HTTP ' + response.status);
        const server = response.headers.get('X-Served-By') || '(unknown frontend)';
        counts.set(server, (counts.get(server) || 0) + 1);
        requests.push('Request ' + i + ': ' + server);
        result.textContent = requests.join('\n');
      }
      const summary = Array.from(counts, ([server, count]) => server + ': ' + count + ' request(s)');
      return requests.join('\n') + '\n\nDistribution:\n' + summary.join('\n');
    });
  </script>
</body>
</html>`))
