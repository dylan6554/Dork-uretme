package main

type App struct{}

func NewApp() *App {
	return &App{}
}

func (a *App) Dorkuret(input string) []string {

	domain, pdfdork, xlsdork, pptdork, docdork, Webdork,
		sifredork, admindork, phpdork, logdork, logindork,
		sqldork, yedekdork, yenimetin := parse(input)

	return dorkuretme(domain, pdfdork, xlsdork, docdork, pptdork,
		Webdork, sifredork, admindork, phpdork,
		logdork, logindork, sqldork, yedekdork, yenimetin)
}
