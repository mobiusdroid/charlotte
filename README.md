# charlotte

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
