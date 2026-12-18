package main

import (
	"bufio"
	"flag"
	"fmt"
	"html"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

func convert_lastmod(lmh string) string {
	lm, err := time.Parse(time.RFC1123, lmh)
	if err != nil {
		return time.Now().Format("2006-01-02")
	}
	return lm.Format("2006-01-02")
}

func convert_url(ul string) string {
	u, err := url.Parse(ul)
	if err != nil {
		panic(err)
	}
	return html.EscapeString(u.String())
}

func main() {

	address := flag.String("a", "http://www.example.com", "URL to scrape, must begin with http:// or https://")
	filename := flag.String("f", "sitemap.xml", "Full path to the sitemap file name, i.e. /home/user/sitemap.xml")
	flag.Parse()

	parsed_url, err := url.Parse(*address)
	if err != nil {
		panic(err)
	}

	if (parsed_url.Scheme != "http" && parsed_url.Scheme != "https") || parsed_url.Hostname() == "" {
		fmt.Fprintln(os.Stderr, "URL must begin with http:// or https://")
		os.Exit(1)
	}

	file, err := os.OpenFile(*filename, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		panic(err)
	}

	datawriter := bufio.NewWriter(file)

	datawriter.WriteString("<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n")
	datawriter.WriteString("<urlset xmlns=\"http://www.sitemaps.org/schemas/sitemap/0.9\">\n")

	c := colly.NewCollector(
		colly.UserAgent("Sitemap Generator"),
		colly.AllowedDomains(parsed_url.Hostname()),
		colly.URLFilters(
			regexp.MustCompile("(http|https)://.+$"),
		),
	)

	c.OnHTML("a[href]", func(e *colly.HTMLElement) {
		link := strings.Split(e.Attr("href"), "#")[0]
		c.Visit(e.Request.AbsoluteURL(link))
	})

	c.OnResponseHeaders(func(r *colly.Response) {
		fmt.Println("Adding", r.Request.URL.String())

		lastmod_header := r.Headers.Get("Last-Modified")
		lastmod := convert_lastmod(lastmod_header)

		esc_url := convert_url(r.Request.URL.String())

		datawriter.WriteString(" <url>\n")
		datawriter.WriteString("  <loc>" + esc_url + "</loc>\n")
		if lastmod_header != "" {
			datawriter.WriteString("  <lastmod>" + lastmod + "</lastmod>\n")
		}
		datawriter.WriteString(" </url>\n")
	})

	err = c.Visit(*address)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Could not crawl", *address+":", err)
		os.Exit(1)
	}

	datawriter.WriteString("</urlset>")

	if err := datawriter.Flush(); err != nil {
		panic(err)
	}
	if err := file.Close(); err != nil {
		panic(err)
	}
}
