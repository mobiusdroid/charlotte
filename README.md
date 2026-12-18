# charlotte

[![ci](https://github.com/mobiusdroid/charlotte/actions/workflows/ci.yaml/badge.svg)](https://github.com/mobiusdroid/charlotte/actions/workflows/ci.yaml)
[![Go version](https://img.shields.io/github/go-mod/go-version/mobiusdroid/rabbit)](https://github.com/mobiusdroid/charlotte/blob/main/go.mod)
[![MIT license](https://img.shields.io/badge/license-MIT-green)](https://github.com/mobiusdroid/charlotte/blob/main/LICENSE)

I originally wrote this in 2020 but it never worked fully. Re-vamping now in 2026 to produce fully-functioning and compliant sitemaps.

This is a quick and dirty sitemap generator written in Go. The sitemap output should be fully compliant with Google's specifications found here: https://support.google.com/webmasters/answer/183668?hl=en

Google does not endorse this application, obviously.

The name "charlotte" comes from "Charlotte's Web" in reference to the intelligent spider Charlotte who writes words in her web.

### Prerequisites

```
Golang + golang environment configured
```

### Installing

Clone the repo somewhere:

```
git clone git@github.com:mobiusdroid/charlotte.git
```

Build the binary:

```
go build -o charlotte main.go
```

Run it with:

```
./charlotte -a http://example.com -f sitemap.xml
```
