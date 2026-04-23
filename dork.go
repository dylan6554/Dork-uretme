package main

import "strings"

func dorkuretme(domain string, pdfdork bool, xlsdork bool, docdork bool, pptdorkbool, Webdork bool,
	sifredork bool, admindork bool, phpdork bool, logdork bool, logindork bool, sqldork bool,
	yedekdork bool, metin []string) []string {
	q := strings.Join(metin, " ")

	var dorks []string

	if pdfdork {
		dorks = append(dorks,
			"filetype:pdf "+q,
			"intitle:"+q+" filetype:pdf",
			"filetype:pdf "+q+" (site:*.gov OR site:*.edu OR site:*.org OR site:*.com)",
			"filetype:pdf "+q+" (report OR document OR archive)",
			"filetype:pdf "+q+" official OR gov OR research",
		)
	}
	if xlsdork {
		dorks = append(dorks,
			"filetype:xlsx "+q,
			"intitle:"+q+" filetype:xlsx",
			"filetype:xlsx "+q+" (site:*.gov OR site:*.edu OR site:*.org OR site:*.com)",
			"filetype:xlsx "+q+" (report OR document OR archive)",
			"filetype:xlsx "+q+" official OR gov OR research",
		)
	}
	if docdork {
		dorks = append(dorks,
			"filetype:docx "+q,
			"intitle:"+q+" filetype:docx",
			"filetype:docx "+q+" (site:*.gov OR site:*.edu OR site:*.org OR site:*.com)",
			"filetype:docx "+q+" (report OR document OR archive)",
			"filetype:docx "+q+" official OR gov OR research",
		)
	}
	if pptdorkbool {
		dorks = append(dorks,
			"filetype:pptx "+q,
			"intitle:"+q+" filetype:pptx",
			"filetype:pptx "+q+" (site:*.gov OR site:*.edu OR site:*.org OR site:*.com)",
			"filetype:pptx "+q+" (report OR document OR archive)",
			"filetype:pptx "+q+" official OR gov OR research",
		)
	}

	if Webdork {
		dorks = append(dorks,
			"site:"+domain+" "+q,
			"site:"+domain+" inurl:login OR admin OR panel",
			"site:"+domain+" intitle:"+q,
		)
	}

	if sifredork {
		dorks = append(dorks,
			"intext:password filetype:log | filetype:txt "+q,
			"intext:şifre filetype:log | filetype:txt "+q,
		)
	}

	if admindork {
		dorks = append(dorks,
			"inurl:admin intitle:login "+q,
			"inurl:admin intitle:\"Index of\" "+q,
			"inurl:admin intitle:admin "+q,
			"inurl:admin intitle:dashboard "+q,
		)
	}
	if phpdork {
		dorks = append(dorks,
			"\"PHP Fatal error:\" ext:log OR ext:txt "+q,
			"intitle:\"index of\" \"configuration.php\" "+q,
			"intitle:\"index of\" \"wp-config.php.old\" | \"wp-config.php.backup\" "+q,
			"intitle:\"index of\" \"config.php.txt\" "+q,
			"site:*.* inurl:php_error.log "+q,
			"intitle:\"phpinfo\" intext:\"HTTP_HOST\" "+q,
		)
	}

	if logdork {
		dorks = append(dorks,
			"\"PHP Fatal error:\" ext:log OR ext:txt "+q,
			"inurl:php_error.log "+q,
			"inurl:\"/wp-content/debug.log\" "+q,
			"filetype:log intext:\"Account Number\" "+q,
			"intitle:index.of /logs.txt "+q,
		)
	}
	if logindork {
		dorks = append(dorks,
			"intitle:\"SSL Network Extender Login\" -checkpoint.com "+q,
			"allintitle:\"code-server login\" "+q,
			"inurl:\"UserLogin/\" intitle:\"Panel\" "+q,
			"site:admin.*.* inurl:login "+q,
		)
	}
	if sqldork {
		dorks = append(dorks,
			"site:"+domain+" ext:sql",
			"site:"+domain+" inurl:backup",
			"site:"+domain+" filetype:sql",
			"intitle:\"index of\" \".sql\" "+q,
			"intitle:\"index of\" \"database.sql\" "+q,
			"inurl:backup filetype:sql "+q,
			"\"structure\" ext:sql "+q,
			"\"-- phpMyAdmin SQL Dump\" ext:txt "+q,
			"inurl:wp-config.txt intext:mysql "+q,
		)
	}
	if yedekdork {
		dorks = append(dorks,
			"intitle:\"index of\" \"backup\" "+q,
			"intitle:\"index of\" \"backup.zip\" "+q,
			"intitle:\"index of\" \"backup.sql\" "+q,
			"intitle:\"index of\" \"wp-config.php.backup\" "+q,
			"intitle:\"index of\" \"wp-config.php.old\" "+q,
			"inurl:backup filetype:sql "+q,
			"intitle:\"database\" \"backup\" filetype:sql "+q,
			"inurl:/backup/ intitle:\"index of\" "+q,
		)

	}
	if !pdfdork && !docdork && !xlsdork && !pptdorkbool && !Webdork && !sifredork && !admindork && !phpdork && !logdork && !logindork && !sqldork && !yedekdork {
		dorks = append(dorks,
			"site:"+domain+" "+q,
			q+" filetype:pdf OR doc OR xls",
			"site:pastebin.com "+q,
		)
	}

	return dorks
}
