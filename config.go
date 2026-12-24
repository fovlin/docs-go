package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultConfigFile  = "config/docs.json"
	defaultSidebarFile = "config/sidebar.json"
	defaultSrcDir      = "docs"
	defaultOutDir      = "dist"
	defaultPublicDir   = "public"
	defaultThemeCSS    = "theme/theme.css"
	defaultTitle       = "DOCS_GO"
	defaultLogoFile    = "/docs-go.svg"
	defaultDescription = "Documentation built with docs-go."
	defaultLang        = "en"
	defaultMarkdown    = "goldmark"
)

type Config struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Lang        string `json:"lang"`

	SrcDir    string `json:"src_dir"`
	OutDir    string `json:"out_dir"`
	PublicDir string `json:"public_dir"`
	ThemeCSS  string `json:"theme_css"`

	MarkdownParser string `json:"markdown_parser"`

	CleanURLs   bool   `json:"clean_urls"`
	SiteURL     string `json:"site_url"`
	SidebarFile string `json:"sidebar_file"`
	Sitemap     bool   `json:"sitemap"`

	Logo       string `json:"logo"`
	Favicon    string `json:"favicon"`
	Appearance string `json:"appearance"`

	Nav         []NavItem    `json:"nav"`
	SocialLinks []SocialLink `json:"social_links"`
	UI          UIConfig     `json:"ui"`

	Outline     OutlineConfig `json:"outline"`
	EditLink    string        `json:"edit_link"`
	LastUpdated bool          `json:"last_updated"`
	PrevNext    bool          `json:"prev_next"`
	PrevText    string        `json:"prev_text"`
	NextText    string        `json:"next_text"`
}

type NavItem struct {
	Text        string `json:"text"`
	Link        string `json:"link"`
	ActiveMatch string `json:"active_match"`
}

type SocialLink struct {
	Icon  string `json:"icon"`
	Link  string `json:"link"`
	Label string `json:"label"`
}

type UIConfig struct {
	SkipToContent string `json:"skip_to_content"`
	Menu          string `json:"menu"`
	PageMenu      string `json:"page_menu"`
	Theme         string `json:"theme"`
	EditPage      string `json:"edit_page"`
	LastUpdated   string `json:"last_updated"`
	NotFoundTitle string `json:"not_found_title"`
	NotFoundText  string `json:"not_found_text"`
	BackHome      string `json:"back_home"`
	Copy          string `json:"copy"`
	Copied        string `json:"copied"`
}

type OutlineConfig struct {
	Label string `json:"label"`
	Level []int  `json:"level"`
}

func defaults() Config {
	config := Config{
		CleanURLs:   true,
		LastUpdated: true,
		PrevNext:    true,
	}
	config.applyDefaults()
	return config
}

func loadConfig(projectRoot string, configFile string) (Config, string, error) {
	if configFile == "" {
		configFile = defaultConfigFile
	}

	path := configFile
	if !filepath.IsAbs(path) {
		path = filepath.Join(projectRoot, path)
	}

	absolute, err := filepath.Abs(path)
	if err != nil {
		return Config{}, "", fmt.Errorf("config path: %w", err)
	}

	data, err := os.ReadFile(absolute)
	if err != nil {
		if os.IsNotExist(err) {
			return Config{}, absolute, fmt.Errorf("no %s: run `docs-go init` first", filepath.Base(absolute))
		}
		return Config{}, absolute, fmt.Errorf("read config: %w", err)
	}

	config := defaults()
	if err := json.Unmarshal(data, &config); err != nil {
		return Config{}, absolute, fmt.Errorf("parse %s: %w", absolute, err)
	}

	config.applyDefaults()
	if err := config.validate(); err != nil {
		return Config{}, absolute, fmt.Errorf("%s: %w", absolute, err)
	}

	return config, absolute, nil
}

func (config *Config) applyDefaults() {
	config.Title = firstNonEmpty(config.Title, defaultTitle)
	config.Description = firstNonEmpty(config.Description, defaultDescription)
	config.Lang = firstNonEmpty(config.Lang, defaultLang)
	config.SrcDir = firstNonEmpty(config.SrcDir, defaultSrcDir)
	config.OutDir = firstNonEmpty(config.OutDir, defaultOutDir)
	config.PublicDir = firstNonEmpty(config.PublicDir, defaultPublicDir)
	config.SidebarFile = firstNonEmpty(config.SidebarFile, defaultSidebarFile)
	config.Logo = firstNonEmpty(config.Logo, defaultLogoFile)

	config.MarkdownParser = firstNonEmpty(config.MarkdownParser, defaultMarkdown)
	config.SiteURL = strings.TrimSpace(config.SiteURL)
	config.ThemeCSS = strings.TrimSpace(config.ThemeCSS)
	config.Logo = strings.TrimSpace(config.Logo)
	config.Favicon = strings.TrimSpace(config.Favicon)
	config.EditLink = strings.TrimSpace(config.EditLink)

	if config.Appearance != "light" && config.Appearance != "dark" {
		config.Appearance = "auto"
	}

	config.Outline.Label = firstNonEmpty(config.Outline.Label, "On this page")
	config.Outline.Level = normalizeLevels(config.Outline.Level)

	config.PrevText = firstNonEmpty(config.PrevText, "Previous page")
	config.NextText = firstNonEmpty(config.NextText, "Next page")

	if config.Nav == nil {
		config.Nav = []NavItem{}
	}
	if config.SocialLinks == nil {
		config.SocialLinks = []SocialLink{}
	}

	config.UI.SkipToContent = firstNonEmpty(config.UI.SkipToContent, "Skip to content")
	config.UI.Menu = firstNonEmpty(config.UI.Menu, "Menu")
	config.UI.PageMenu = firstNonEmpty(config.UI.PageMenu, "Page menu")
	config.UI.Theme = firstNonEmpty(config.UI.Theme, "Toggle theme")
	config.UI.EditPage = firstNonEmpty(config.UI.EditPage, "Edit this page")
	config.UI.LastUpdated = firstNonEmpty(config.UI.LastUpdated, "Last updated")
	config.UI.NotFoundTitle = firstNonEmpty(config.UI.NotFoundTitle, "Page not found")
	config.UI.NotFoundText = firstNonEmpty(config.UI.NotFoundText, "The page you are looking for does not exist or has moved.")
	config.UI.BackHome = firstNonEmpty(config.UI.BackHome, "Back to home")
	config.UI.Copy = firstNonEmpty(config.UI.Copy, "Copy")
	config.UI.Copied = firstNonEmpty(config.UI.Copied, "Copied")
}

func (config Config) validate() error {
	if config.SiteURL != "" {
		parsed, err := url.Parse(config.SiteURL)
		if err != nil || parsed.Scheme == "" || parsed.Host == "" {
			return fmt.Errorf("site_url must be an absolute URL")
		}
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return fmt.Errorf("site_url must start with http:// or https://")
		}
	}

	if config.Sitemap && config.SiteURL == "" {
		return fmt.Errorf("sitemap requires site_url")
	}

	if config.MarkdownParser != "goldmark" && config.MarkdownParser != "builtin" {
		return fmt.Errorf("markdown_parser must be goldmark or builtin")
	}

	return nil
}

func normalizeLevels(levels []int) []int {
	filtered := make([]int, 0, len(levels))
	for _, level := range levels {
		if level >= 1 && level <= 6 {
			filtered = append(filtered, level)
		}
	}
	if len(filtered) == 0 {
		return []int{2, 3}
	}
	return filtered
}

func firstNonEmpty(value string, fallback string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return fallback
	}
	return value
}

func applyConfigOverrides(config *Config, src string, out string) {
	if src != "" {
		config.SrcDir = src
	}
	if out != "" {
		config.OutDir = out
	}
}
