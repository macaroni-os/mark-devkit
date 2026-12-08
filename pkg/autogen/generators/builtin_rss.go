/*
	Copyright © 2024-2025 Macaroni OS Linux
	See AUTHORS and LICENSE for the license details and contributors.
*/

package generators

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/macaroni-os/mark-devkit/pkg/helpers"
	"github.com/macaroni-os/mark-devkit/pkg/kit"
	"github.com/macaroni-os/mark-devkit/pkg/logger"
	"github.com/macaroni-os/mark-devkit/pkg/specs"

	"github.com/geaaru/rest-guard/pkg/guard"
	guard_specs "github.com/geaaru/rest-guard/pkg/specs"
)

// Default artifact patterns for RSS feeds (source archives only)
var defaultArtifactPatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)\.tar\.(xz|gz|bz2|zst)$`),
}

// Default exclude patterns for RSS feeds (binaries, docs, etc.)
var defaultExcludePatterns = []*regexp.Regexp{
	regexp.MustCompile(`(?i)-w32-`),
	regexp.MustCompile(`(?i)-win`),
	regexp.MustCompile(`(?i)-linux-`),
	regexp.MustCompile(`(?i)-git-hourly`),
	regexp.MustCompile(`(?i)-git-daily`),
	regexp.MustCompile(`(?i)-snapshot`),
	regexp.MustCompile(`(?i)-dev`),
	regexp.MustCompile(`(?i)-rc[0-9]`),
	regexp.MustCompile(`(?i)\.txt$`),
	regexp.MustCompile(`(?i)\.sha[256]$`),
	regexp.MustCompile(`(?i)\.sig$`),
	regexp.MustCompile(`(?i)\.asc$`),
	regexp.MustCompile(`(?i)\.md5$`),
}

// RSSItem represents a parsed RSS/Atom feed entry with extracted metadata
type RSSItem struct {
	Title        string          `xml:"title"`
	Link         string          `xml:"link"`
	Guid         string          `xml:"guid"`
	MediaContent MediaContentXml `xml:"content"`
	Updated      string          `xml:"http://www.w3.org/2005/Atom updated"`
	ExtraInfo    string          `xml:"https://sourceforge.net/api/files.rdf# extra-info"`
	Sourceforge  bool            `xml:"https://sourceforge.net/api/sfelements.rdf# element"`
}

// RssFeed represents a parsed RSS 2.0 feed
type RssFeed struct {
	XMLName xml.Name  `xml:"rss"`
	Items   []RSSItem `xml:"channel>item"`
}

// AtomFeed represents a parsed Atom feed
type AtomFeed struct {
	XMLName xml.Name    `xml:"http://www.w3.org/2005/Atom feed"`
	Entries []AtomEntry `xml:"http://www.w3.org/2005/Atom entry"`
}

// AtomEntry represents an Atom feed entry
type AtomEntry struct {
	Title   string     `xml:"title"`
	Links   []AtomLink `xml:"link"`
	Updated string     `xml:"updated"`
}

// AtomLink represents an Atom link element
type AtomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
}

// SourceforgeRssFeed represents a SourceForge-specific RSS feed with extra metadata
type SourceforgeRssFeed struct {
	XMLName xml.Name `xml:"http://www.w3.org/1999/02/22-rdf-syntax-ns# RDF"`
	Items   []SFItem `xml:"item"`
}

// SFItem represents a SourceForge RSS feed item with extra info
type SFItem struct {
	Title        string          `xml:"title"`
	Link         string          `xml:"link"`
	Guid         string          `xml:"guid"`
	ExtraInfo    string          `xml:"https://sourceforge.net/api/files.rdf# extra-info"`
	MediaContent MediaContentXml `xml:"content"`
}

// MediaContentXml represents media:content element
type MediaContentXml struct {
	URL      string `xml:"url,attr"`
	Hash     string `xml:"hash,attr"`
	HashText string `xml:"http://video.search.yahoo.com/mrss/ hash"`
	Filesize string `xml:"filesize,attr"`
}

// RssGenerator handles version and artifact enumeration from RSS/Atom feeds
type RssGenerator struct {
	*BaseGenerator
	RestGuard    *guard.RestGuard
	MapServices  map[string]*guard_specs.RestService
	RateLimit    string
	RateDuration string
	UserAgent    string
}

// NewRssGenerator creates a new RssGenerator instance
func NewRssGenerator(opts map[string]string) *RssGenerator {
	log := logger.GetDefaultLogger()
	rg, _ := guard.NewRestGuard(log.Config.GetRest())

	// Override the default check redirect
	rg.Client.CheckRedirect = kit.CheckRedirect
	ans := &RssGenerator{
		BaseGenerator: NewBaseGenerator(opts),
		RestGuard:     rg,
		UserAgent:     "rss-generator/1.0",
	}

	// Set storage
	storage := *log.Config.GetStorage()
	mServicesI, ok := storage[specs.GeneratorBuiltinRss]
	if ok {
		ans.MapServices, _ = mServicesI.(map[string]*guard_specs.RestService)
	} else {
		// POST: storage is not initialized.
		ans.MapServices = make(map[string]*guard_specs.RestService, 0)
		storage[specs.GeneratorBuiltinRss] = ans.MapServices
	}

	if limit, present := opts[guard_specs.ServiceRateLimiter]; present {
		log.DebugC(fmt.Sprintf(
			":brain: Using rate limit %s...", limit))
		ans.RateLimit = limit
	}

	if limitDuration, present := opts["limit_duration"]; present {
		log.DebugC(fmt.Sprintf(
			":brain: Using rate duration %s...", limitDuration))
		ans.RateDuration = limitDuration
	}

	return ans
}

// GetRestGuardService retrieves or creates a RestService for rate limiting
func (g *RssGenerator) GetRestGuardService(service string) *guard_specs.RestService {
	var ans *guard_specs.RestService = nil
	if s, present := g.MapServices[service]; present {
		ans = s.Clone()
		// Ensure same rate limiter
		ans.RateLimiter = s.RateLimiter
	} else {
		log := logger.GetDefaultLogger()
		ans = guard_specs.NewRestService(service)
		ans.Retries = 3
		ans.SetOption(guard_specs.ServiceRateLimiter, g.RateLimit)
		if g.RateDuration != "" {
			duration, err := time.ParseDuration(g.RateDuration)
			if err != nil {
				log.DebugC(fmt.Sprintf(
					":brain:[%s] Error on processing duration %s: %s", service,
					g.RateDuration, err.Error()))
				ans.SetRateLimiter()
			} else {
				ans.SetRateLimiterWithDuration(duration)
			}
		} else {
			ans.SetRateLimiter()
		}
	}

	return ans
}

// GetType returns the generator type string
func (g *RssGenerator) GetType() string {
	return specs.GeneratorBuiltinRss
}

// rssArtifact is one source file discovered in an RSS feed.
type rssArtifact struct {
	Download string
	Name     string
	MD5      string
}

// collectVersionLinks maps each version to all matching source artifacts.
func collectVersionLinks(items []rssFeedItem, matcher string, artifactPatterns,
	excludePatterns []*regexp.Regexp) map[string][]rssArtifact {
	links := make(map[string][]rssArtifact)
	seen := make(map[string]map[string]bool)
	for _, item := range items {
		version := extractVersionFromTitle(item.Title, matcher)
		if version == "" || !isDesiredArtifact(item.Title, artifactPatterns, excludePatterns) {
			continue
		}
		if item.Download == "" {
			continue
		}
		name := item.Name
		if name == "" {
			name = path.Base(item.Download)
		}
		if seen[version] == nil {
			seen[version] = make(map[string]bool)
		}
		if seen[version][item.Download] {
			continue
		}
		seen[version][item.Download] = true
		links[version] = append(links[version], rssArtifact{
			Download: item.Download,
			Name:     name,
			MD5:      item.MD5,
		})
	}
	return links
}

// fetchRssFeed fetches and parses an RSS/Atom feed, returning items
func (g *RssGenerator) fetchRssFeed(feedUrl string) ([]RSSItem, error) {
	uri, err := url.Parse(feedUrl)
	if err != nil {
		return nil, fmt.Errorf("[%s] invalid RSS URL: %w", "rss", err)
	}

	ssl := uri.Scheme == "https"

	// Use rest-guard for the request
	var node guard_specs.RestNode
	resource := ""
	if !strings.HasSuffix(feedUrl, "/") {
		resource = path.Base(uri.Path)
	}

	// Get the service for rate limiting
	service := g.GetRestGuardService(uri.Host)
	if g.UserAgent != "" {
		service.SetOption("User-Agent", g.UserAgent)
	}

	// Add node for this host
	node = *guard_specs.NewRestNode(uri.Host, uri.Host+path.Dir(uri.Path), ssl)
	service.AddNode(&node)

	t := service.GetTicket()
	defer t.Rip()

	// Forward the feed URL query arguments (e.g. SourceForge
	// ?path=/pkg) inside the request path: rest-guard rebuilds
	// retries from t.Path, so a post-hoc req.URL mutation would
	// drop them on retry.
	reqPath := "/" + resource
	if uri.RawQuery != "" {
		reqPath += "?" + uri.RawQuery
	}

	_, err = g.RestGuard.CreateRequest(t, "GET", reqPath)
	if err != nil {
		return nil, fmt.Errorf("[%s] error creating request: %w", "rss", err)
	}

	err = g.RestGuard.Do(t)
	if err != nil {
		if t.Response != nil {
			return nil, fmt.Errorf("[%s] %s - %s - %s", "rss", uri.Path, err.Error(), t.Response.Status)
		} else {
			return nil, fmt.Errorf("[%s] %s - %s", "rss", uri.Path, err.Error())
		}
	}

	if t.Response.Body == nil {
		return nil, fmt.Errorf("[%s] Received invalid response body", "rss")
	}

	// Parse the response body
	items, err := parseXmlFeed(t.Response.Body)
	if err != nil {
		return nil, fmt.Errorf("[%s] failed to parse feed: %w", "rss", err)
	}

	return items, nil
}

// parseXmlFeed parses an XML response body as either RSS 2.0 or Atom
func parseXmlFeed(body interface{}) ([]RSSItem, error) {
	// The body from rest-guard is an io.ReadCloser, we need to read it first
	reader, ok := body.(interface{ Read([]byte) (int, error) })
	if !ok {
		return nil, fmt.Errorf("[%s] unexpected body type %T", "rss", body)
	}

	// Read the body
	if rc, ok := body.(interface{ Close() error }); ok {
		defer rc.Close()
	}

	// Read all content
	content := &strings.Builder{}
	if _, err := io.Copy(content, reader.(io.Reader)); err != nil {
		return nil, fmt.Errorf("[%s] error reading body: %w", "rss", err)
	}

	xmlData := content.String()

	// Try to detect feed type and parse accordingly
	// RSS 2.0: <rss> or <rss version=...>
	// Atom: <feed xmlns="http://www.w3.org/2005/Atom">
	// SourceForge RDF: <rdf:RDF xmlns:rdf=...>

	var items []RSSItem

	// Try RSS 2.0
	var rssFeed RssFeed
	if err := xml.Unmarshal([]byte(xmlData), &rssFeed); err == nil && len(rssFeed.Items) > 0 {
		items = make([]RSSItem, len(rssFeed.Items))
		for i, item := range rssFeed.Items {
			items[i] = item
		}
		return items, nil
	}

	// Try Atom
	var atomFeed AtomFeed
	if err := xml.Unmarshal([]byte(xmlData), &atomFeed); err == nil && len(atomFeed.Entries) > 0 {
		items = make([]RSSItem, len(atomFeed.Entries))
		for i, entry := range atomFeed.Entries {
			items[i] = RSSItem{
				Title:   entry.Title,
				Updated: entry.Updated,
			}
			for _, link := range entry.Links {
				if link.Rel == "alternate" || link.Rel == "" {
					items[i].Link = link.Href
					break
				}
			}
			// If no alternate link, use first link
			if items[i].Link == "" && len(entry.Links) > 0 {
				items[i].Link = entry.Links[0].Href
			}
		}
		return items, nil
	}

	// Try SourceForge RDF
	var sfFeed SourceforgeRssFeed
	if err := xml.Unmarshal([]byte(xmlData), &sfFeed); err == nil && len(sfFeed.Items) > 0 {
		items = make([]RSSItem, len(sfFeed.Items))
		for i, item := range sfFeed.Items {
			items[i] = RSSItem{
				Title:        item.Title,
				Link:         item.Link,
				Guid:         item.Guid,
				MediaContent: item.MediaContent,
			}
		}
		return items, nil
	}

	// Regex fallback for feeds with malformed or unexpected XML.
	titleRe := regexp.MustCompile(`(?is)<title>\s*(?:<!\[CDATA\[)?\s*([^<\]]+)`)
	linkRe := regexp.MustCompile(`(?is)<link>\s*([^<]+)`)
	titles := titleRe.FindAllStringSubmatch(xmlData, -1)
	links := linkRe.FindAllStringSubmatch(xmlData, -1)
	limit := len(titles)
	if len(links) < limit {
		limit = len(links)
	}
	if limit > 0 {
		items = make([]RSSItem, 0, limit)
		for i := 0; i < limit; i++ {
			items = append(items, RSSItem{
				Title: strings.TrimSpace(titles[i][1]),
				Link:  strings.TrimSpace(links[i][1]),
			})
		}
		return items, nil
	}

	return nil, fmt.Errorf("[%s] could not parse feed as RSS, Atom, or SourceForge RDF", "rss")
}

// extractVersionFromTitle extracts a version string from a title using a regex matcher
func extractVersionFromTitle(title, matcher string) string {
	if matcher == "" {
		// Try to extract version from filename pattern
		// Look for version-like patterns: X.Y.Z, X.Y.Z-date, YYYYMMDD
		basename := title
		if strings.Contains(title, "/") {
			parts := strings.Split(title, "/")
			basename = parts[len(parts)-1]
		}
		re := regexp.MustCompile(`[-_](\d+(?:\.\d+)*)`)
		match := re.FindStringSubmatch(basename)
		if len(match) > 1 {
			return match[1]
		}
		return ""
	}

	re := regexp.MustCompile(matcher)
	match := re.FindStringSubmatch(title)
	if len(match) > 1 {
		raw := match[1]
		// If capture includes path separator, take only the version portion
		if strings.Contains(raw, "/") {
			parts := strings.Split(raw, "/")
			return parts[0]
		}
		return raw
	}
	return ""
}

// isDesiredArtifact checks if an artifact matches the desired patterns and is not excluded
func isDesiredArtifact(title string, artifactPatterns []*regexp.Regexp, excludePatterns []*regexp.Regexp) bool {
	basename := title
	if strings.Contains(title, "/") {
		parts := strings.Split(title, "/")
		basename = parts[len(parts)-1]
	}

	// Check exclusions on FULL title (path-level patterns appear in path)
	for _, pat := range excludePatterns {
		if pat.MatchString(title) {
			return false
		}
	}

	// Check inclusions on basename
	if len(artifactPatterns) > 0 {
		for _, pat := range artifactPatterns {
			if pat.MatchString(basename) {
				return true
			}
		}
		return false
	}

	// No inclusion patterns = accept all non-excluded
	return true
}

// rssFeedItem represents an item from an RSS feed after parsing
type rssFeedItem struct {
	Title    string
	Download string
	Name     string
	Version  string
	Size     int64
	MD5      string
	Updated  string
}

// fetchAndParseRss fetches an RSS feed and parses it into structured items
func (g *RssGenerator) fetchAndParseRss(feedUrl string) ([]rssFeedItem, error) {
	log := logger.GetDefaultLogger()

	// Fetch the feed
	itemsRaw, err := g.fetchRssFeed(feedUrl)
	if err != nil {
		return nil, err
	}

	// Parse items into rssFeedItem structs
	var items []rssFeedItem
	for _, item := range itemsRaw {
		name := path.Base(item.Title)
		if name == "" || name == "." || name == "/" {
			name = path.Base(item.Link)
		}
		f := rssFeedItem{
			Title:    item.Title,
			Download: item.Link,
			Name:     name,
			Size:     0,
			MD5:      "",
			Updated:  item.Updated,
		}

		// Prefer media:content's direct download URL and metadata when present.
		if item.MediaContent.URL != "" {
			f.Download = item.MediaContent.URL
		} else if item.Guid != "" && f.Download == "" {
			f.Download = item.Guid
		}

		if item.MediaContent.Filesize != "" {
			fmt.Sscanf(item.MediaContent.Filesize, "%d", &f.Size)
		}

		hash := item.MediaContent.Hash
		if item.MediaContent.HashText != "" {
			hash = item.MediaContent.HashText
		}
		if hash != "" {
			f.MD5 = strings.TrimSpace(hash)
		}

		items = append(items, f)
	}

	log.DebugC(fmt.Sprintf("[rss] Fetched %d items from %s", len(items), feedUrl))
	return items, nil
}

// processVars copies atom variables before binding pn for template rendering.
func processVars(atom *specs.AutogenAtom) map[string]interface{} {
	vars := make(map[string]interface{}, len(atom.Vars)+1)
	for k, v := range atom.Vars {
		vars[k] = v
	}
	vars["pn"] = atom.Name
	return vars
}

// rssAsMap normalizes YAML maps from specs and legacy vars blocks.
func rssAsMap(v interface{}) map[string]interface{} {
	switch m := v.(type) {
	case map[string]interface{}:
		return m
	case map[interface{}]interface{}:
		ans := make(map[string]interface{}, len(m))
		for k, val := range m {
			if key, ok := k.(string); ok {
				ans[key] = val
			}
		}
		return ans
	}
	return nil
}

func rssString(m map[string]interface{}, key string) string {
	if v, ok := m[key]; ok {
		if s, ok := v.(string); ok {
			return s
		}
	}
	return ""
}

func rssStrings(v interface{}) []string {
	switch s := v.(type) {
	case []string:
		return append([]string{}, s...)
	case []interface{}:
		ans := make([]string, 0, len(s))
		for _, item := range s {
			if str, ok := item.(string); ok {
				ans = append(ans, str)
			}
		}
		return ans
	}
	return nil
}

// rssProps returns the modern rss block or the legacy rss_feed in vars.
func rssProps(atom *specs.AutogenAtom) *specs.AutogenRssProps {
	ans := atom.Rss
	if ans == nil && atom.Vars != nil {
		m := rssAsMap(atom.Vars["rss_feed"])
		if m == nil {
			return nil
		}
		ans = &specs.AutogenRssProps{
			Url:             rssString(m, "url"),
			Matcher:         rssString(m, "matcher"),
			ArtifactPattern: rssString(m, "artifact_pattern"),
			ExcludePatterns: rssStrings(m["exclude_patterns"]),
			Exclude:         rssStrings(m["exclude"]),
		}
		if b, ok := m["enable_default_excludes"].(bool); ok {
			ans.EnableDefaultExcludes = &b
		}
	}
	if ans == nil {
		return nil
	}

	// Accept the custom generator's nested artifacts_filter as an alias.
	if atom.Vars != nil {
		flt := rssAsMap(atom.Vars["artifacts_filter"])
		if flt != nil {
			if ans.ArtifactPattern == "" {
				ans.ArtifactPattern = rssString(flt, "artifact_pattern")
			}
			ans.ExcludePatterns = append(ans.ExcludePatterns,
				rssStrings(flt["exclude_patterns"])...)
		}
	}
	return ans
}

func compileRssPatterns(atom string, patterns []string) ([]*regexp.Regexp, error) {
	ans := make([]*regexp.Regexp, 0, len(patterns))
	for _, pattern := range patterns {
		re, err := regexp.Compile(pattern)
		if err != nil {
			return nil, fmt.Errorf("[%s] invalid RSS artifact exclude %q: %w", atom, pattern, err)
		}
		ans = append(ans, re)
	}
	return ans, nil
}

// buildExcludePatterns resolves the effective exclude patterns for a spec.
//
// Spec excludes fully replace the built-in defaults when present. The
// defaults apply only when the spec declares no excludes and
// enable_default_excludes is not explicitly false.
func buildExcludePatterns(atomName string,
	rss *specs.AutogenRssProps) ([]*regexp.Regexp, error) {
	userExcludes := append(append([]string{}, rss.Exclude...),
		rss.ExcludePatterns...)
	defaultsOn := rss.EnableDefaultExcludes == nil || *rss.EnableDefaultExcludes
	if len(userExcludes) > 0 || !defaultsOn {
		return compileRssPatterns(atomName, userExcludes)
	}
	return append([]*regexp.Regexp{}, defaultExcludePatterns...), nil
}

// rssAssets returns top-level assets or the custom generator's legacy vars.assets.
func rssAssets(atom *specs.AutogenAtom) []*specs.AutogenAsset {
	if len(atom.Assets) > 0 {
		return atom.Assets
	}
	if atom.Vars == nil {
		return nil
	}
	raw, ok := atom.Vars["assets"]
	if !ok {
		return nil
	}
	items, ok := raw.([]interface{})
	if !ok {
		return nil
	}

	ans := make([]*specs.AutogenAsset, 0, len(items))
	for _, item := range items {
		m := rssAsMap(item)
		if m == nil {
			continue
		}
		asset := &specs.AutogenAsset{
			Use:     rssString(m, "use"),
			Name:    rssString(m, "name"),
			Matcher: rssString(m, "matcher"),
			Prefix:  rssString(m, "prefix"),
			Url:     rssString(m, "url"),
		}
		if local, ok := m["local"].(bool); ok {
			asset.Local = &local
		}
		ans = append(ans, asset)
	}
	return ans
}

// buildAssetArtefacts applies spec assets to the selected RSS artifacts.
func buildAssetArtefacts(atom *specs.AutogenAtom, values map[string]interface{},
	available []rssArtifact) ([]*specs.AutogenArtefact, error) {
	ans := []*specs.AutogenArtefact{}

	assets := rssAssets(atom)
	for _, asset := range assets {
		name, err := helpers.RenderContentWithTemplates(
			asset.Name, "", "", "asset.name", values, []string{},
		)
		if err != nil {
			return nil, err
		}

		var srcURI string
		var hashes map[string]string

		switch {
		case asset.Url != "":
			srcURI, err = helpers.RenderContentWithTemplates(
				asset.Url, "", "", "asset.url", values, []string{},
			)
			if err != nil {
				return nil, err
			}

		case asset.Matcher != "":
			matcher, err := helpers.RenderContentWithTemplates(
				asset.Matcher, "", "", "asset.matcher", values, []string{},
			)
			if err != nil {
				return nil, err
			}
			re, err := regexp.Compile(matcher)
			if err != nil {
				return nil, fmt.Errorf("[%s] invalid asset matcher %q: %w", atom.Name, matcher, err)
			}
			found := false
			for _, art := range available {
				if re.MatchString(art.Name) {
					found = true
					srcURI = art.Download
					if name == "" {
						name = art.Name
					}
					if art.MD5 != "" {
						hashes = map[string]string{"md5": strings.ToLower(art.MD5)}
					}
					break
				}
			}
			if !found {
				return nil, fmt.Errorf("[%s] no RSS artifact found for matcher %s", atom.Name, matcher)
			}

		case asset.Prefix != "":
			prefix, err := helpers.RenderContentWithTemplates(
				asset.Prefix, "", "", "asset.prefix", values, []string{},
			)
			if err != nil {
				return nil, err
			}
			if name == "" {
				return nil, fmt.Errorf("[%s] asset prefix needs a name", atom.Name)
			}
			if !strings.HasSuffix(prefix, "/") {
				prefix += "/"
			}
			srcURI = prefix + name

		case name != "":
			for _, art := range available {
				if art.Name == name {
					srcURI = art.Download
					if art.MD5 != "" {
						hashes = map[string]string{"md5": strings.ToLower(art.MD5)}
					}
					break
				}
			}
			if srcURI == "" {
				return nil, fmt.Errorf("[%s] no RSS artifact named %s", atom.Name, name)
			}

		default:
			return nil, fmt.Errorf("[%s] asset without url, matcher, prefix, or name", atom.Name)
		}

		if name == "" {
			name = path.Base(srcURI)
		}
		ans = append(ans, &specs.AutogenArtefact{
			SrcUri: []string{srcURI},
			Use:    asset.Use,
			Name:   name,
			Hashes: hashes,
			Local:  asset.Local,
		})
	}
	return ans, nil
}

func applyRssVersionPin(links map[string][]rssArtifact, versions []string,
	requested string) ([]string, map[string][]rssArtifact, error) {
	if requested == "" || requested == "latest" {
		return versions, links, nil
	}
	selected, ok := links[requested]
	if !ok {
		return nil, nil, fmt.Errorf(
			"requested version %s not found in RSS feed", requested)
	}
	return []string{requested}, map[string][]rssArtifact{requested: selected}, nil
}

// Process fetches the RSS feed, extracts versions and artifacts
func (g *RssGenerator) Process(atom *specs.AutogenAtom) (*map[string]interface{}, error) {
	log := logger.GetDefaultLogger()
	ans := make(map[string]interface{}, 0)
	vars := processVars(atom)

	versionVar := ""
	if v, ok := vars["version"].(string); ok {
		versionVar = v
	} else if v, ok := vars["version"]; ok {
		versionVar = fmt.Sprint(v)
	}

	rss := rssProps(atom)
	assets := rssAssets(atom)
	if rss == nil || (rss.Url == "" && rss.Matcher == "") {
		if len(assets) > 0 && versionVar != "" {
			ans["versions"] = []string{versionVar}
			ans["links"] = map[string][]rssArtifact{}
			return &ans, nil
		}
		return nil, fmt.Errorf("[%s] No RSS URL defined!", atom.Name)
	}
	if rss.Url == "" {
		return nil, fmt.Errorf("[%s] No RSS URL defined!", atom.Name)
	}
	if rss.Matcher == "" {
		return nil, fmt.Errorf("[%s] No RSS matcher defined!", atom.Name)
	}

	if atom.OverrideUserAgent != "" {
		g.UserAgent = atom.OverrideUserAgent
	}

	// Render the RSS URL with template variables
	rssUrl, err := helpers.RenderContentWithTemplates(
		rss.Url, "", "", "rss.url", vars, []string{},
	)
	if err != nil {
		return nil, fmt.Errorf("[%s] error on render rss.url: %w", atom.Name, err)
	}

	rssMatcher, err := helpers.RenderContentWithTemplates(
		rss.Matcher, "", "", "rss.matcher", vars, []string{},
	)
	if err != nil {
		return nil, fmt.Errorf("[%s] error on render rss.matcher: %w", atom.Name, err)
	}

	// Artifact filters: source archives by default, plus spec-specific patterns.
	artifactPatterns := defaultArtifactPatterns
	if rss.ArtifactPattern != "" {
		re, err := regexp.Compile(rss.ArtifactPattern)
		if err != nil {
			return nil, fmt.Errorf("[%s] invalid RSS artifact pattern %q: %w",
				atom.Name, rss.ArtifactPattern, err)
		}
		artifactPatterns = []*regexp.Regexp{re}
	}

	excludePatterns, err := buildExcludePatterns(atom.Name, rss)
	if err != nil {
		return nil, err
	}

	log.DebugC(fmt.Sprintf(
		"[rss] Using RSS URL %s with matcher %s...", rssUrl, rssMatcher))

	// Merge every feed we can reach; mirrors are optional.
	feedUrls := []string{rssUrl}
	for _, mirror := range rss.Mirrors {
		mirrorUrl, err := helpers.RenderContentWithTemplates(
			mirror, "", "", "rss.mirror", vars, []string{},
		)
		if err != nil {
			log.DebugC(fmt.Sprintf("[rss] Error rendering mirror URL %s: %s", mirror, err.Error()))
			continue
		}
		feedUrls = append(feedUrls, mirrorUrl)
	}

	var allItems []rssFeedItem
	for i, feedUrl := range feedUrls {
		log.DebugC(fmt.Sprintf("[rss] Trying feed URL %d: %s", i+1, feedUrl))
		items, err := g.fetchAndParseRss(feedUrl)
		if err != nil {
			log.DebugC(fmt.Sprintf("[rss] Feed URL %s failed: %s", feedUrl, err.Error()))
			continue
		}
		allItems = append(allItems, items...)
	}

	if len(allItems) == 0 {
		if len(assets) > 0 && versionVar != "" {
			ans["versions"] = []string{versionVar}
			ans["links"] = map[string][]rssArtifact{}
			return &ans, nil
		}
		return nil, fmt.Errorf("[%s] No items found in RSS feed", atom.Name)
	}

	links := collectVersionLinks(allItems, rssMatcher, artifactPatterns, excludePatterns)
	if len(links) == 0 {
		if len(assets) > 0 && versionVar != "" {
			ans["versions"] = []string{versionVar}
			ans["links"] = links
			return &ans, nil
		}
		return nil, fmt.Errorf("[%s] No versions found in RSS feed with matcher %s",
			atom.Name, rssMatcher)
	}

	versions := make([]string, 0, len(links))
	for version := range links {
		versions = append(versions, version)
	}

	versions, links, pinErr := applyRssVersionPin(links, versions, versionVar)
	if pinErr != nil {
		return nil, fmt.Errorf("[%s] %w", atom.Name, pinErr)
	}

	ans["url"] = rssUrl
	ans["versions"] = versions
	ans["links"] = links
	ans["selected_version"] = versions[0]
	if len(links[versions[0]]) > 0 {
		ans["src_uri"] = links[versions[0]][0].Download
	}

	log.DebugC(fmt.Sprintf("[rss] Found %d version(s) for %s: %v",
		len(versions), atom.Name, versions))

	return &ans, nil
}

// SetVersion builds artifacts for a specific version
func (g *RssGenerator) SetVersion(atom *specs.AutogenAtom, version string,
	mapref *map[string]interface{}) error {
	values := *mapref
	originalVersion, _ := values["original_version"].(string)
	links, _ := values["links"].(map[string][]rssArtifact)
	rss := rssProps(atom)

	var selected []rssArtifact
	if links != nil {
		selected = links[originalVersion]
		if len(selected) == 0 {
			selected = links[version]
		}
	}

	tarballName := ""
	if atom.Tarball != "" {
		var err error
		tarballName, err = helpers.RenderContentWithTemplates(
			atom.Tarball, "", "", "artefact.tarball", values, []string{},
		)
		if err != nil {
			return err
		}
	}

	artefacts := []*specs.AutogenArtefact{}
	assets := rssAssets(atom)

	if len(assets) > 0 {
		var err error
		artefacts, err = buildAssetArtefacts(atom, values, selected)
		if err != nil {
			return err
		}
	} else {
		ignore := atom.IgnoreArtefacts != nil && *atom.IgnoreArtefacts
		if rss != nil && rss.IgnoreArtefacts != nil && *rss.IgnoreArtefacts {
			ignore = true
		}

		if !ignore {
			if len(selected) == 0 {
				if len(links) == 0 {
					return fmt.Errorf("[%s] RSS process phase did not produce versions", atom.Name)
				}
				return fmt.Errorf("[%s] version %s not found in RSS feed", atom.Name, version)
			}
			for _, art := range selected {
				name := art.Name
				if name == "" {
					name = path.Base(art.Download)
				}
				if tarballName != "" {
					name = tarballName
				}

				var hashes map[string]string
				if art.MD5 != "" {
					hashes = map[string]string{"md5": strings.ToLower(art.MD5)}
				}

				artefacts = append(artefacts, &specs.AutogenArtefact{
					SrcUri: []string{art.Download},
					Name:   name,
					Hashes: hashes,
				})
			}
		}
	}

	values["artefacts"] = artefacts
	if len(artefacts) > 0 && len(artefacts[0].SrcUri) > 0 {
		values["src_uri"] = artefacts[0].SrcUri[0]
	}

	delete(values, "versions")
	delete(values, "links")

	return nil
}
