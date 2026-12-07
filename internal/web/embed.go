package web

import "embed"

//go:embed all:static/spa
var SPAFiles embed.FS

// StaticFiles holds the stylesheet shared by the two server-rendered pages. It is deliberately
// separate from SPAFiles: `all:static` would embed whatever build output happens to sit in
// static/spa on this machine, which would make the binary's contents depend on local state.
//
//go:embed static/server.css
var StaticFiles embed.FS

//go:embed templates/*
var TemplateFiles embed.FS
