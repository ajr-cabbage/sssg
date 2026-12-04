package initialize

const HTMLTEMPLATE string = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title>{{ Title }}</title>
  <link rel="stylesheet" href="/assets/index.css">
</head>
<body>
  <header class="title-bar">
      <div class="title-bar__nav">
          <a href="/">{{ Site Name }}</a>
      </div>
  </header>
  <div class="layout">
    <aside class="sidebar">
      <ul class="sidebar__list">
      {{ Sidebar }}
      </ul>
    </aside>
    <main class="content">
      {{ Content }}
    </main>
  </div>

  <footer class="footer">
    <p>&copy; 2026 Small Shitty Software Co. All rights reserved.</p>
  </footer>

</body>
</html>
`

const CSSDEFAULT string = `/* Shitty Default Theme */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

:root {
  --sd-bg: #292825;
  --sd-surface: #41423b;
  --sd-overlay: #586e75;
  --sd-text: #dbdbcc;
  --sd-muted: #9983c9;
  --sd-green: #a0b400;
  --sd-yellow: #c59900;
  --sd-yellow-dark: #dedda6;
  --sd-violet: #6c71c4;

  --color-bg: var(--sd-bg);
  --color-surface: var(--sd-surface);
  --color-overlay: var(--sd-bg);
  --color-text: var(--sd-text);
  --color-text-muted: var(--sd-muted);
  --color-accent: var(--sd-violet);
  --color-accent-alt: var(--sd-violet);
  --color-code: var(--sd-green);
  --color-title: var(--sd-yellow);
  --color-title-muted: var(--sd-yellow-dark);
  --color-border: var(--sd-overlay);
  --title-bar-height: 56px;
}

body {
  font-family: 'Zed Mono', 'Lilex', 'IBM Plex Mono', monospace;
  background-color: var(--color-bg);
  color: var(--color-text);
  line-height: 1.6;
}

a {
  color: var(--color-accent);
  text-decoration: none;
}

a:hover {
  text-decoration: underline;
}

/* Title Bar */
.title-bar {
  position: sticky;
  top: 0;
  z-index: 100;
  height: var(--title-bar-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1.5rem;
  background-color: var(--color-surface);
  border-bottom: 1px solid var(--color-border);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.title-bar__title {
  font-size: 1.25rem;
  font-weight: 700;
  color: var(--color-title);
}

.title-bar__nav {
  font-size: 1.25rem;
  display: flex;
  gap: 1.25rem;
}

.title-bar__nav a {
  color: var(--color-title);
  font-weight: 500;
}

.title-bar__nav a:hover {
  color: var(--color-accent);
  text-decoration: none;
}

/* Layout: sidebar + content */
.layout {
  display: flex;
  align-items: flex-start;
  max-width: 1500px;
  margin: 1.5rem auto;
  gap: 1.5rem;
  padding: 0 1rem;
}

/* Sidebar */
.sidebar {
  position: sticky;
  top: 0;
  flex: 0 0 250px;
  background-color: var(--color-surface);
  border: 1px solid var(--color-border);
  /*border-radius: 4px;*/
  padding: 1rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
  overflow-y: visible;
}

.sidebar__heading {
  font-size: 1rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-title-muted);
  margin-bottom: 0.75rem;
}

.sidebar__list {
  list-style: none;
}

.sidebar__list li {
  padding: 0.25rem 0.25rem;
}

.sidebar__list a {
  display: block;
  padding: 0.25rem 0.25rem;
  /*border-radius: 4px;*/
  color: var(--color-text);
}

.sidebar__list a:hover {
  background-color: var(--color-overlay);
  color: var(--color-accent);
  text-decoration: none;
}

/* Main content */
.content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding-left: 25px;
}

.content h1 {
    font-size: 2rem;
    color: var(--color-title)
}

.content h2 {
    color: var(--color-title-muted)
}

.content
ul ul,
ul ol,
ol ul,
ol ol {
    padding-left: 20px;
    margin-left: 0px;
}

.content code {
    font-size: 1rem;
    font-weight: 700;
    color: var(--color-code);
}

table {
    border-collapse: collapse;
    width: 100%;
}

table, th, td {
    border: 1px solid #333;
}

th, td {
    padding: 8px 12px;
    text-align: left;
}

/* Footer */
.footer {
  text-align: center;
  padding: 1.5rem;
  color: var(--color-text-muted);
  font-size: 0.875rem;
}

/* Responsive: stack sidebar above content on narrow screens */
@media (max-width: 720px) {
  .layout {
    flex-direction: column;
  }

  .sidebar {
    position: static;
    flex: none;
    width: 100%;
    max-height: none;
  }
}
`
const CSSTOKYONIGHT string = `/* Tokyo Night Theme */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

:root {
  --tn-bg: #1a1b26;
  --tn-surface: #16161e;
  --tn-overlay: #202330;
  --tn-text: #a9b1d6;
  --tn-muted: #787c99;
  --tn-code: #9ece6a;
  --tn-title: #e0af68;
  --tn-title-muted: #ff9e64;
  --tn-accent: #7dcfff;
  --tn-accent-alt: #bb9af7;
  --tn-border: #101014;

  --color-bg: var(--tn-bg);
  --color-surface: var(--tn-surface);
  --color-overlay: var(--tn-overlay);
  --color-text: var(--tn-text);
  --color-text-muted: var(--tn-muted);
  --color-accent: var(--tn-accent);
  --color-accent-alt: var(--tn-accent-alt);
  --color-code: var(--tn-code);
  --color-title: var(--tn-title);
  --color-title-muted: var(--tn-title-muted);
  --color-border: var(--tn-border);
  --title-bar-height: 56px;
}

body {
  font-family: 'JetBrains Mono', 'Fira Code', 'IBM Plex Mono', monospace;
  background-color: var(--color-bg);
  color: var(--color-text);
  line-height: 1.6;
}

a {
  color: var(--color-accent);
  text-decoration: none;
}

a:hover {
  text-decoration: underline;
}

/* Title Bar */
.title-bar {
  position: sticky;
  top: 0;
  z-index: 100;
  height: var(--title-bar-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1.5rem;
  background-color: var(--color-surface);
  border-bottom: 1px solid var(--color-border);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.title-bar__title {
  font-size: 1.25rem;
  font-weight: 700;
  color: var(--color-title);
}

.title-bar__nav {
  font-size: 1.25rem;
  display: flex;
  gap: 1.25rem;
}

.title-bar__nav a {
  color: var(--color-title);
  font-weight: 500;
}

.title-bar__nav a:hover {
  color: var(--color-accent);
  text-decoration: none;
}

/* Layout: sidebar + content */
.layout {
  display: flex;
  align-items: flex-start;
  max-width: 1500px;
  margin: 1.5rem auto;
  gap: 1.5rem;
  padding: 0 1rem;
}

/* Sidebar */
.sidebar {
  position: sticky;
  top: 0;
  flex: 0 0 250px;
  background-color: var(--color-surface);
  border: 1px solid var(--color-border);
  /*border-radius: 4px;*/
  padding: 1rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
  overflow-y: visible;
}

.sidebar__heading {
  font-size: 1rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-title-muted);
  margin-bottom: 0.75rem;
}

.sidebar__list {
  list-style: none;
}

.sidebar__list li {
  padding: 0.25rem 0.25rem;
}

.sidebar__list a {
  display: block;
  padding: 0.25rem 0.25rem;
  /*border-radius: 4px;*/
  color: var(--color-text);
}

.sidebar__list a:hover {
  background-color: var(--color-overlay);
  color: var(--color-accent);
  text-decoration: none;
}

/* Main content */
.content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding-left: 25px;
}

.content h1 {
    font-size: 2rem;
    color: var(--color-title)
}

.content h2 {
    color: var(--color-title-muted)
}

.content
ul ul,
ul ol,
ol ul,
ol ol {
    padding-left: 20px;
    margin-left: 0px;
}

.content code {
    font-size: 1rem;
    font-weight: 700;
    color: var(--color-code);
}

table {
    border-collapse: collapse;
    width: 100%;
}

table, th, td {
    border: 1px solid #333;
}

th, td {
    padding: 8px 12px;
    text-align: left;
}

/* Footer */
.footer {
  text-align: center;
  padding: 1.5rem;
  color: var(--color-text-muted);
  font-size: 0.875rem;
}

/* Responsive: stack sidebar above content on narrow screens */
@media (max-width: 720px) {
  .layout {
    flex-direction: column;
  }

  .sidebar {
    position: static;
    flex: none;
    width: 100%;
    max-height: none;
  }
}
`

const CSSCATPPUCCIN string = `/* Catppuccin Mocha Theme */
* {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

:root {
  --cm-bg: #27273b;
  --cm-surface: #181825;
  --cm-overlay: #313244;
  --cm-text: #cdd6f4;
  --cm-muted: #9399b2;
  --cm-code: #a6e3a1;
  --cm-title: #f9e2af;
  --cm-title-muted: #fab387;
  --cm-accent: #cba6f7;
  --cm-accent-alt: #74c7ec;
  --cm-border: #313244;

  --color-bg: var(--cm-bg);
  --color-surface: var(--cm-surface);
  --color-overlay: var(--cm-overlay);
  --color-text: var(--cm-text);
  --color-text-muted: var(--cm-muted);
  --color-accent: var(--cm-accent);
  --color-accent-alt: var(--cm-accent-alt);
  --color-code: var(--cm-code);
  --color-title: var(--cm-title);
  --color-title-muted: var(--cm-title-muted);
  --color-border: var(--cm-border);
  --title-bar-height: 56px;
}

body {
  font-family: 'JetBrains Mono', 'Fira Code', 'IBM Plex Mono', monospace;
  background-color: var(--color-bg);
  color: var(--color-text);
  line-height: 1.6;
}

a {
  color: var(--color-accent);
  text-decoration: none;
}

a:hover {
  text-decoration: underline;
}

/* Title Bar */
.title-bar {
  position: sticky;
  top: 0;
  z-index: 100;
  height: var(--title-bar-height);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 1.5rem;
  background-color: var(--color-surface);
  border-bottom: 1px solid var(--color-border);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
}

.title-bar__title {
  font-size: 1.25rem;
  font-weight: 700;
  color: var(--color-title);
}

.title-bar__nav {
  font-size: 1.25rem;
  display: flex;
  gap: 1.25rem;
}

.title-bar__nav a {
  color: var(--color-title);
  font-weight: 500;
}

.title-bar__nav a:hover {
  color: var(--color-accent);
  text-decoration: none;
}

/* Layout: sidebar + content */
.layout {
  display: flex;
  align-items: flex-start;
  max-width: 1500px;
  margin: 1.5rem auto;
  gap: 1.5rem;
  padding: 0 1rem;
}

/* Sidebar */
.sidebar {
  position: sticky;
  top: 0;
  flex: 0 0 250px;
  background-color: var(--color-surface);
  border: 1px solid var(--color-border);
  /*border-radius: 4px;*/
  padding: 1rem;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.35);
  overflow-y: visible;
}

.sidebar__heading {
  font-size: 1rem;
  text-transform: uppercase;
  letter-spacing: 0.08em;
  color: var(--color-title-muted);
  margin-bottom: 0.75rem;
}

.sidebar__list {
  list-style: none;
}

.sidebar__list li {
  padding: 0.25rem 0.25rem;
}

.sidebar__list a {
  display: block;
  padding: 0.25rem 0.25rem;
  /*border-radius: 4px;*/
  color: var(--color-text);
}

.sidebar__list a:hover {
  background-color: var(--color-overlay);
  color: var(--color-accent);
  text-decoration: none;
}

/* Main content */
.content {
  flex: 1;
  min-width: 0;
  display: flex;
  flex-direction: column;
  gap: 1.25rem;
  padding-left: 25px;
}

.content h1 {
    font-size: 2rem;
    color: var(--color-title)
}

.content h2 {
    color: var(--color-title-muted)
}

.content
ul ul,
ul ol,
ol ul,
ol ol {
    padding-left: 20px;
    margin-left: 0px;
}

.content code {
    font-size: 1rem;
    font-weight: 700;
    color: var(--color-code);
}

table {
    border-collapse: collapse;
    width: 100%;
}

table, th, td {
    border: 1px solid #333;
}

th, td {
    padding: 8px 12px;
    text-align: left;
}

/* Footer */
.footer {
  text-align: center;
  padding: 1.5rem;
  color: var(--color-text-muted);
  font-size: 0.875rem;
}

/* Responsive: stack sidebar above content on narrow screens */
@media (max-width: 720px) {
  .layout {
    flex-direction: column;
  }

  .sidebar {
    position: static;
    flex: none;
    width: 100%;
    max-height: none;
  }
}
`
