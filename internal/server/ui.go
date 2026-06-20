package server

// ponytail: inline string — no extra .html file needed
const uiHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>defanger</title>
<style>
:root {
  --n0: #2E3440;
  --n1: #3B4252;
  --n2: #434C5E;
  --n3: #4C566A;
  --s0: #D8DEE9;
  --s1: #E5E9F0;
  --f0: #8FBCBB;
  --f1: #88C0D0;
  --f2: #81A1C1;
  --f3: #5E81AC;
  --red: #BF616A;
  --grn: #A3BE8C;
  --yel: #EBCB8B;
  --mono: 'Cascadia Code','Fira Code','JetBrains Mono','SF Mono',Consolas,'Liberation Mono',monospace;
}

*, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }

body {
  min-height: 100vh;
  background: var(--n0);
  color: var(--s0);
  font-family: var(--mono);
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  padding: 2rem 1.5rem;
  gap: 0;
}

.wrap {
  width: 100%;
  max-width: 580px;
  display: flex;
  flex-direction: column;
  gap: 1.75rem;
}

/* ── header ─────────────────────────────────── */
header { display: flex; flex-direction: column; gap: 0.3rem; }

.logo {
  font-size: clamp(2rem, 6vw, 2.75rem);
  font-weight: 700;
  color: var(--f1);
  letter-spacing: -0.03em;
  line-height: 1;
}

.cursor {
  display: inline-block;
  width: 0.55em;
  height: 1em;
  background: var(--f1);
  margin-left: 2px;
  vertical-align: text-bottom;
  animation: blink 1.1s step-end infinite;
}

@keyframes blink {
  0%, 100% { opacity: 1; }
  50%       { opacity: 0; }
}

.tagline {
  font-size: 0.7rem;
  letter-spacing: 0.18em;
  text-transform: uppercase;
  color: var(--n3);
}

/* ── form ────────────────────────────────────── */
.field { display: flex; flex-direction: column; gap: 0.45rem; }

label {
  font-size: 0.68rem;
  letter-spacing: 0.14em;
  text-transform: uppercase;
  color: var(--n3);
}

input[type="text"] {
  width: 100%;
  background: var(--n1);
  border: 1px solid var(--n2);
  border-radius: 3px;
  color: var(--s0);
  font-family: var(--mono);
  font-size: 0.95rem;
  padding: 0.8rem 1rem;
  outline: none;
  transition: border-color 0.12s, box-shadow 0.12s;
  caret-color: var(--f1);
}

input[type="text"]:focus {
  border-color: var(--f1);
  box-shadow: 0 0 0 3px rgba(136,192,208,.12);
}

input[type="text"]::placeholder { color: var(--n3); }

button.defang {
  width: 100%;
  background: var(--f3);
  border: none;
  border-radius: 3px;
  color: var(--s1);
  cursor: pointer;
  font-family: var(--mono);
  font-size: 0.8rem;
  font-weight: 600;
  letter-spacing: 0.18em;
  padding: 0.85rem;
  text-transform: uppercase;
  transition: background 0.12s, transform 0.08s;
}

button.defang:hover  { background: var(--f2); }
button.defang:active { transform: scaleY(0.97); }

/* ── result ──────────────────────────────────── */
.result {
  display: none;
  flex-direction: column;
  gap: 0.5rem;
}

.result.show {
  display: flex;
  animation: rise 0.18s ease;
}

@keyframes rise {
  from { opacity: 0; transform: translateY(6px); }
  to   { opacity: 1; transform: translateY(0);   }
}

.result-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.badge {
  font-size: 0.65rem;
  letter-spacing: 0.16em;
  text-transform: uppercase;
  padding: 0.2rem 0.55rem;
  border-radius: 2px;
  background: rgba(163,190,140,.15);
  color: var(--grn);
  border: 1px solid rgba(163,190,140,.3);
}

.badge.error-badge {
  background: rgba(191,97,106,.15);
  color: var(--red);
  border-color: rgba(191,97,106,.3);
}

button.copy {
  background: none;
  border: 1px solid var(--n2);
  border-radius: 2px;
  color: var(--n3);
  cursor: pointer;
  font-family: var(--mono);
  font-size: 0.65rem;
  letter-spacing: 0.1em;
  padding: 0.2rem 0.6rem;
  text-transform: uppercase;
  transition: border-color 0.12s, color 0.12s;
}

button.copy:hover {
  border-color: var(--f1);
  color: var(--f1);
}

.result-value {
  background: var(--n1);
  border: 1px solid var(--n2);
  border-left: 3px solid var(--f1);
  border-radius: 3px;
  color: var(--f1);
  font-family: var(--mono);
  font-size: 0.95rem;
  line-height: 1.5;
  padding: 0.9rem 1rem;
  word-break: break-all;
  user-select: all;
}

.result-value.error {
  border-left-color: var(--red);
  color: var(--red);
}

/* ── footer ──────────────────────────────────── */
footer {
  font-size: 0.65rem;
  letter-spacing: 0.1em;
  color: var(--n2);
  text-align: center;
  text-transform: uppercase;
}

footer a { color: var(--n3); text-decoration: none; }
footer a:hover { color: var(--f1); }
</style>
</head>
<body>
<div class="wrap">
  <header>
    <div class="logo">defanger<span class="cursor"></span></div>
    <div class="tagline">IOC Defanging Utility &middot; IETF Draft Compliant</div>
  </header>

  <div class="field">
    <label for="q">IP Address or URL</label>
    <input id="q" type="text" placeholder="10.10.10.10 or https://example.com"
           autocomplete="off" autocorrect="off" spellcheck="false">
  </div>

  <button class="defang" onclick="runDefang()">Defang</button>

  <div class="result" id="result">
    <div class="result-meta">
      <span class="badge" id="badge"></span>
      <button class="copy" onclick="copyResult()">Copy</button>
    </div>
    <div class="result-value" id="value"></div>
  </div>

  <footer><a href="/api?q=10.10.10.10">API</a> &middot; <a href="https://gitlab.com/endekasoft/defanger">Repo</a> &middot; <a href="https://endekasoft.gitlab.io/defanger">Docs</a></footer>
</div>

<script>
const input  = document.getElementById('q');
const result = document.getElementById('result');
const badge  = document.getElementById('badge');
const value  = document.getElementById('value');

input.addEventListener('keydown', e => { if (e.key === 'Enter') runDefang(); });

async function runDefang() {
  const q = input.value.trim();
  if (!q) return;

  result.classList.remove('show');
  await new Promise(r => requestAnimationFrame(r));

  try {
    const res  = await fetch('/api?q=' + encodeURIComponent(q));
    const data = await res.json();

    if (data.error) {
      badge.textContent = 'error';
      badge.className   = 'badge error-badge';
      value.textContent = data.error;
      value.className   = 'result-value error';
    } else {
      badge.textContent = data.type;
      badge.className   = 'badge';
      value.textContent = data.defanged;
      value.className   = 'result-value';
    }
  } catch (_) {
    badge.textContent = 'error';
    badge.className   = 'badge error-badge';
    value.textContent = 'request failed';
    value.className   = 'result-value error';
  }

  result.classList.add('show');
}

function copyResult() {
  const text = value.textContent;
  if (text) navigator.clipboard.writeText(text);
}
</script>
</body>
</html>`
