package generate

import (
	"fmt"
	"log/slog"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/closeencoders/arcstatic/config"
	"github.com/closeencoders/arcstatic/source"
)

type converter struct {
	ctx      *config.SiteContext
	markdown Markdown
	renderer Renderer
}

func NewConverter(ctx *config.SiteContext, markdown Markdown, renderer Renderer) *converter {
	return &converter{ctx: ctx, markdown: markdown, renderer: renderer}
}

func (c *converter) ToContent(rawFile []byte, content *source.ContentEntity, metadata *source.SiteMetadata) ([]byte, error) {

	_, body, err := source.SplitFileContent(rawFile, c.ctx.FrontmatterToken)
	if err != nil {
		slog.Warn("unable to extract frontmatter, continuing with defaults", "name", content.FileName, "err", err)
	}

	canonicalUrl, _ := url.Parse(c.ctx.SiteURL)
	canonicalUrl = canonicalUrl.JoinPath(canonicalUrl.Path, content.ContentMetadata.Url)
	if !c.ctx.FullHtmlPaths && !strings.HasSuffix(canonicalUrl.String(), "/") {
		canonicalUrl = canonicalUrl.JoinPath("/")
	}
	if content.ContentMetadata.Image != "" && !strings.HasPrefix(content.ContentMetadata.Image, "/") {
		content.ContentMetadata.Image = "/" + content.ContentMetadata.Image
	}
	renderMap := map[string]interface{}{
		"Metadata":     content.ContentMetadata,
		"CanonicalURL": canonicalUrl.String(),
		"Taxonomy":     metadata.GetFlattenedTaxonomy(),
		"SiteUrl":      c.ctx.SiteURL,
		"Copy":         c.ctx.Copy,
	}
	for k, v := range metadata.Contents {
		renderMap[k] = v
	}

	body, err = c.renderer.Render(renderMap, string(body))
	if err != nil {
		return body, fmt.Errorf("unable to render body: %w", err)
	}

	// TODO: Type detection should happen in the source phase
	fileExt := strings.ToLower(filepath.Ext(content.FileName))
	if fileExt == ".md" {
		htmlResult, err := c.markdown.ToHtml(body)
		if err != nil {
			return body, fmt.Errorf("markdown conversion for %s failed: %w", content.FileName, err)
		}
		body = htmlResult.HTML
		renderMap["TOC"] = string(htmlResult.TOC)
	}

	body, err = c.renderer.Render(renderMap, string(body))
	if err != nil {
		return body, fmt.Errorf("unable to render body: %w", err)
	}

	// TODO: Add multi-stage template render loop here
	templateId := content.ContentMetadata.TemplateId
	templateStr := string(c.ctx.TemplateMap[templateId])

	if strings.TrimSpace(templateStr) != "" {
		renderMap["Body"] = string(body)
		body, err = c.renderer.Render(renderMap, templateStr)
		if err != nil {
			return body, fmt.Errorf("unable to render body with template %s for entity %s: %w", templateId, content.FileName, err)
		}
	}

	return body, nil
}
