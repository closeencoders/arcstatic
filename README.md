# Arcstatic

<table><thead><tr><th>Branch</th><th>Go Version</th><th>Status</th><th>Coverage</th></tr></thead><tbody><tr><td><a href="https://github.com/closeencoders/arcstatic/tree/main">main</a></td><td><a href="https://github.com/closeencoders/arcstatic/blob/main/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/closeencoders/arcstatic.svg" alt="Main Go Version"></a></td><td><a href="https://github.com/closeencoders/arcstatic/actions/workflows/go.yml?query=branch%3Amain"><img src="https://github.com/closeencoders/arcstatic/actions/workflows/go.yml/badge.svg?branch=main" alt="Main Status"></a></td><td><a href="https://github.com/closeencoders/arcstatic/actions"><img src="https://raw.githubusercontent.com/closeencoders/arcstatic/badges/.badges/main/coverage.svg?branch=main" alt="Main Coverage"></a></td></tr><tr><td><a href="https://github.com/closeencoders/arcstatic/tree/dev">dev</a></td><td><a href="https://github.com/closeencoders/arcstatic/blob/dev/go.mod"><img src="https://img.shields.io/github/go-mod/go-version/closeencoders/arcstatic.svg" alt="Dev Go Version"></a></td><td><a href="https://github.com/closeencoders/arcstatic/actions/workflows/go.yml?query=branch%3Adev"><img src="https://github.com/closeencoders/arcstatic/actions/workflows/go.yml/badge.svg?branch=dev" alt="Dev Status"></a></td><td><a href="https://github.com/closeencoders/arcstatic/actions"><img src="https://raw.githubusercontent.com/closeencoders/arcstatic/badges/.badges/dev/coverage.svg?branch=dev" alt="Dev Coverage"></a></td></tr></tbody></table>

Arcstatic is a simple static site generator practice/learning project. While originally not intended for a production environment, I do personally use it for my own projects. I occasionally talk about this project and others on my [blog](https://closeencoders.com/blog/).

**(Documentation work in progress, this code is not fully released or completed yet)**

## Example Commands

```
Usage:
  arcstatic [flags]            (Run base functionality. This may eventually be abstracted to commands, but I like the simplicity)
  arcstatic [command] [flags]  (Run additional functionality)

Available Commands:
  completion  Generate the autocompletion script for the specified shell
  help        Help about any command
  init        create basic project
  show        show or print functions

Flags:
  -b, --build        builds static site from provided resources
  -h, --help         help for arcstatic
  -i, --in string    override default site context current working directory input location, defaults to current location
  -o, --out string   override default site context current working directory out location, defaults to input location
  -p, --port int     port number to file serve the site, if the serve command is not used, this is ignored (default 8000)
  -s, --serve        serve static site from provided resources, currently only for testing
  -v, --verbose      run verbose with debug logs, this will attempt to override any config file settings
```

### Build

The build command converts Markdown and HTML files into static pages using Go templates and Goldmark. Themes, plugin overrides, and custom Goldmark configuration are not yet supported, and assets are copied only when explicitly configured to avoid unnecessary duplication.

Default Location:
```
arcstatic --build
arcstatic -b
```

Specified Location:
```
arcstatic --in ./raw/website --build
arcstatic -i ./raw/website -b
```

### Serve

This currently is ONLY meant for testing locally.

Default Localhost Port 8000
```
arcstatic --in ./rendered/website --serve
arcstatic -i ./rendered/website -s
```

Localhost Port Override 4000:
```
arcstatic --in ./rendered/website --port 4000 --serve
arcstatic -i ./rendered/website -p 4000 -s
```

## Taxonomy

The taxonomy is a bit opinionated for now and is structured as follows:

`Type --> Category --> Tag`

The type has a default that represents the most accessible way to iterate through all valid content rendered in the system.

## Example Configuration

Create an `arcconfig.yml` file in the root directory of your project:

```yaml
# Overrides the default post content directory.
# This avoids having to specify -i /your/location on the command line and allows content to be stored separately from the project.
post_input_dir: /override/input/posts/location

page_input_dir: /override/input/pages/location

template_input_dir: /override/input/templates/location
component_input_dir: /override/input/components/location

# The base URL of your site.
site_url: https://yourdomain.zom

# Makes table-of-contents data available for content with detectable headings.
make_toc: true

# Tells the generator to output a posts.json in /assets/data instead of the root of the project.
post_metadata_dir: "/assets/data"

# Assigns a default type to all rendered content.
# This value can be used for querying and looping.
default_type: blog

# Instructs the source loader to allow files without date prefixes e.g. 2006-10-10-mypost.md.
# This could have performance impacts.
allow_nameless_date_sort: true

# Any paths that contains "/ignore/" or "/etc/" will not be included in the sitemap.xml
sitemap_exclusions:
  - /ignore/
  - /etc/
```

## Example Feed

The engine uses Goldmark and Go’s built-in templating to loop over entities while remaining simple and broadly compatible.

### Show Everything

You do not need a template, you can inline everything in the loop based on you default type.

```html
<div ... >
<!-- Represents the default_type override from the example configuration -->
{{range .blog}}
<article>
    <a ... href="{{.Url}}">
        <div>
            {{if .Image}}
            <img src="{{.Image}}" alt="{{.Title}}">
            {{else}}
            <img src="..." ... alt="{{.Title}}">
            {{end}}
        </div>
        <h2 {{.Title}}</h2>
        <div>
            <p>
                {{.Date.Format "Jan 02, 2006"}}
                {{if .Categories}} | {{range $index, $cat := .Categories}}{{if $index}}, {{end}}{{$cat}}{{end}}{{end}}
            </p>
        </div>
        <p>{{if .Description}}{{.Description}}{{end}}</p>
    </a>
</article>
{{end}}
</div>
```

### Show By Type With Limit

If you only want to loop through the most recent items, you can use the nested `limit` function. In this example, the `post-listing-component.html` reference represents a reusable component, the dot "." passes in the current page metadata.

```html
<div>
{{range limit 6 .posts}}{{template "post-listing-component.html" .}}{{end}}
</div>
```

Super simple `post-listing-component.html` example:

```html
<article>
<a href="{{.Url}}">
    <h2>{{.Date.Format "Jan 02, 2006"}} | {{.Title}}</h2>
    <div class="post-card-text"><p data-nosnippet>
        {{if .Type }}{{ .Type }}{{ end }}
        {{if .Categories}} / {{range $index, $cat := .Categories}}{{if $index}}, {{end}}{{$cat}}{{end}}{{end}}
        {{if .Tags}} / {{range $index, $tag := .Tags}}{{if $index}}, {{end}}{{$tag}}{{end}}{{end}}
    </p></div>
</a></article>
```


## Example Page Template

For full templates and examples, checkout out the template repo: <a href="https://github.com/closeencoders/arcstatic-templates">https://github.com/closeencoders/arcstatic-templates</a>

If a page template and a post template exist, the system should default to one or the other depending on whether the content is in the post input or the page input. A custom template override can be applied in the content metadata header.

```yaml
---
title: Learning Arcstatic
date: 2026-03-17
image: /assets/img/posts/2026/example.webp
...
# Apply a custom template
template_id: custom-template.html
...
type: posts
categories:
  - essays
tags:
  - programming
  - software
---
<YOUR CONTENT>
```

For the template, it should work as expected with you metadata available at runtime.

```html
<!doctype html>
<html lang="en">
<head>
    <meta charset="UTF-8">

    <!-- Multiline Conditions -->
    {{ if .Metadata.Image }}
    <link rel="preload" as="image" href="{{ .Metadata.Image }}" fetchpriority="high">
    {{ end }}

    <!-- Pull directly from the metadata of the page frontmatter -->
    <title>{{.Metadata.Title}}</title>
    <meta name="description" content="{{.Metadata.MetaDescription}}">

    <meta property="og:title" content="{{.Metadata.Title}}">
    <meta property="og:description" content="{{.Metadata.MetaDescription}}">
    <meta property="og:url" content="{{.CanonicalURL}}">
    <meta property="og:image" content="{{ if .Metadata.Image }}{{ .Metadata.Image }}{{ else }}/assets/img/logo.svg{{ end }}">
    <meta property="og:image:alt" content="{{.Metadata.Title}}">

    <meta name="twitter:title" content="{{.Metadata.Title}}">
    <meta name="twitter:description" content="{{.Metadata.MetaDescription}}">
</head>
<body>
    <!-- Explicit use of specific template by file name -->
    {{template "header.html" .}}
    <main class="wrap">
        {{.Body | safeHTML}}
    </main>
    {{template "footer.html" .}}
</body>
</html>
```

## Content Nested Components Accept Values

The nested `values` function allows for passing in strings to a component which is pre-rendered before consuming the parent template.

In The Content:
```go
{{template "image-figure.html" (values "ImagePath" "/assets/img/posts/epic-image.webp" "Loading" "lazy" "AltText" "Epic Image")}}
```

In The Template:
```html
<figure>
    <img src="{{.ImagePath}}" {{if .Loading}}loading="{{.Loading}}"{{end}} alt="{{.AltText}}">
    <figcaption>{{.AltText}}</figcaption>
</figure>
```

Expected Output:
```html
<figure>
    <img src="/assets/img/posts/epic-image.webp" loading="lazy" alt="Epic Image">
    <figcaption>Epic Image</figcaption>
</figure>
```

## Ignore Parsing

The transformer in the markdown parser has a condition which will ignore blocks of html with the "ssg-ignore" property.

```html
<div ssg-ignore>will not get parsed as markdown</div>
```
