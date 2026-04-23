package main

import "strings"

func parse(input string) (string, bool, bool, bool, bool, bool, bool,
	bool, bool, bool, bool, bool, bool, []string) {

	input = strings.ToLower(strings.TrimSpace(input))
	kelimeler := strings.Fields(input)

	var yenimetin []string
	pdfdork := false
	xlsdork := false
	docdork := false
	pptdork := false
	Webdork := false
	sifredork := false
	admindork := false
	phpdork := false
	logdork := false
	logindork := false
	sqldork := false
	yedekdork := false
	web := ""

	for _, t := range kelimeler {

		if t == "pdf" {
			pdfdork = true
			continue
		}

		if t == "doc" {
			docdork = true
			continue
		}

		if t == "xls" || t == "xlsx" {
			xlsdork = true
			continue
		}

		if t == "ppt" {
			pptdork = true
			continue
		}

		if strings.Contains(t, ".com") ||
			strings.Contains(t, ".net") ||
			strings.Contains(t, ".org") ||
			strings.Contains(t, ".edu.tr") ||
			strings.Contains(t, ".gov.tr") {

			Webdork = true
			web = t
			continue
		}

		if t == "password" || t == "şifre" {
			sifredork = true
			continue
		}

		if t == "php" {
			phpdork = true
			continue
		}

		if t == "admin" {
			admindork = true
			continue
		}

		if t == "log" || t == "error" || t == "debug" {
			logdork = true
			continue
		}

		if t == "login" || t == "panel" {
			logindork = true
			continue
		}

		if t == "sql" || t == "db" || t == "database" {
			sqldork = true
			continue
		}

		if t == "backup" || t == "yedek" || t == "bak" || t == "old" {
			yedekdork = true
			continue
		}

		yenimetin = append(yenimetin, t)
	}

	return web, pdfdork, xlsdork, pptdork, docdork, Webdork,
		sifredork, admindork, phpdork, logdork,
		logindork, sqldork, yedekdork, yenimetin
}
