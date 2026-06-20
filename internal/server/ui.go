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

textarea {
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
  resize: vertical;
  min-height: 5.5rem;
  line-height: 1.55;
}

textarea:focus {
  border-color: var(--f1);
  box-shadow: 0 0 0 3px rgba(136,192,208,.12);
}

textarea::placeholder { color: var(--n3); }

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

.result-body {
  background: var(--n1);
  border: 1px solid var(--n2);
  border-left: 3px solid var(--f1);
  border-radius: 3px;
  padding: 0.3rem 1rem;
  max-height: 24rem;
  overflow-y: auto;
}

.result-row {
  display: flex;
  align-items: baseline;
  gap: 0.6rem;
  padding: 0.45rem 0;
  border-bottom: 1px solid var(--n2);
}

.result-row:last-child { border-bottom: none; }

.result-row button.copy { margin-left: auto; flex-shrink: 0; }

.result-row .val {
  color: var(--f1);
  font-size: 0.95rem;
  line-height: 1.5;
  word-break: break-all;
  user-select: all;
}

.result-row .val.error { color: var(--red); }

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
    <label for="q">IP Addresses or URLs &mdash; one per line</label>
    <textarea id="q" rows="4" placeholder="10.10.10.10&#10;https://example.com&#10;evil.example.com"
              autocomplete="off" autocorrect="off" spellcheck="false"></textarea>
  </div>

  <button class="defang" onclick="runDefang()">Defang</button>

  <div class="result" id="result">
    <div class="result-meta">
      <span class="badge" id="badge"></span>
      <button class="copy" onclick="copyAll()">Copy All</button>
    </div>
    <div class="result-body" id="rows"></div>
  </div>

  <footer><a href="/api?q=10.10.10.10">API</a> &middot; <a href="https://gitlab.com/endekasoft/defanger">Repo</a> &middot; <a href="https://endekasoft.gitlab.io/defanger">Docs</a></footer>
</div>

<script>
const input  = document.getElementById('q');
const result = document.getElementById('result');
const badge  = document.getElementById('badge');
const rows   = document.getElementById('rows');

input.addEventListener('keydown', e => {
  if (e.key === 'Enter' && (e.ctrlKey || e.metaKey)) runDefang();
});

async function runDefang() {
  const entries = input.value.split('\n')
    .map(s => s.trim())
    .filter(s => s && !s.startsWith('#'));
  if (!entries.length) return;

  result.classList.remove('show');
  await new Promise(r => requestAnimationFrame(r));

  const responses = await Promise.all(entries.map(async q => {
    try {
      const res = await fetch('/api?q=' + encodeURIComponent(q));
      return await res.json();
    } catch (_) {
      return { error: 'request failed' };
    }
  }));

  rows.innerHTML = '';
  let errCount = 0;
  for (const data of responses) {
    const row  = document.createElement('div');
    row.className = 'result-row';
    const b    = document.createElement('span');
    const v    = document.createElement('span');
    if (data.error) {
      errCount++;
      b.className   = 'badge error-badge';
      b.textContent = 'error';
      v.className   = 'val error';
      v.textContent = data.error;
    } else {
      b.className   = 'badge';
      b.textContent = data.type;
      v.className   = 'val';
      v.textContent = data.defanged;
    }
    row.appendChild(b);
    row.appendChild(v);
    if (!data.error) {
      const cp = document.createElement('button');
      cp.className = 'copy';
      cp.textContent = 'Copy';
      cp.addEventListener('click', () => navigator.clipboard.writeText(v.textContent));
      row.appendChild(cp);
    }
    rows.appendChild(row);
  }

  const n = responses.length;
  if (n === 1 && !errCount) {
    badge.textContent = responses[0].type;
    badge.className   = 'badge';
  } else if (errCount === n) {
    badge.textContent = n === 1 ? 'error' : n + ' errors';
    badge.className   = 'badge error-badge';
  } else {
    badge.textContent = n + ' result' + (n > 1 ? 's' : '') + (errCount ? ' (' + errCount + ' error' + (errCount > 1 ? 's' : '') + ')' : '');
    badge.className   = 'badge';
  }

  result.classList.add('show');
}

function copyAll() {
  const vals = [...rows.querySelectorAll('.val:not(.error)')]
    .map(el => el.textContent).join('\n');
  if (vals) navigator.clipboard.writeText(vals);
}
</script>
</body>
</html>`
