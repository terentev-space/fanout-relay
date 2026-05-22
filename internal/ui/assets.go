package ui

import _ "embed"

//go:embed assets/index.html
var indexHTML string

//go:embed assets/login.html
var loginHTML string

//go:embed assets/app.js
var appJS string

//go:embed assets/styles.css
var stylesCSS string
