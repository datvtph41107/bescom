package resources

import "embed"

//go:embed lang/*.json templates/mail/*
var mail embed.FS

// Mail returns the embedded catalogs and templates without a filesystem dependency.
func Mail() embed.FS { return mail }
