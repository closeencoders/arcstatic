package generate

import (
	"bytes"
	"fmt"
	"testing"
	"testing/fstest"

	"github.com/closeencoders/arcstatic/config"
	"github.com/closeencoders/arcstatic/internal/testutil"
	"github.com/closeencoders/arcstatic/source"
)

// TODO: Express full generator behavior treating markdown to html conversion as a black box.
func TestGenerate(t *testing.T) {

	tests := []struct {
		name     string
		fileName string
		fileData []byte
	}{
		{
			name: "Should Run Full Process And Persist Detected Data",

			fileName: "rootpath/fakepostloc/2026-06-01-basic_post.md",
			fileData: []byte("---\ntitle: Text\nimage: /yee/epic/image.webp---\ntest"),
		},
	}

	for _, test := range tests {

		t.Run(test.name, func(t *testing.T) {

			ctx := source.CreateDefaultContext("rootpath")
			ctx.PostInputDir = "fakepostloc"

			store, _ := testutil.NewFakeStorage(fstest.MapFS{test.fileName: &fstest.MapFile{Data: test.fileData}})
			conv, sm, err := createTestData(ctx, store)

			if err != nil {
				t.Fatal("test failed")
			}

			g := NewGenerator(ctx, *conv, store)
			g.Generate(sm)

			testutil.AssertEqual(t, "Image not persisted for generate process", sm.SiteContentEntities[0].ContentMetadata.Image, "/yee/epic/image.webp")
			testutil.AssertEqual(t, "Image type not persisted for generate process", sm.SiteContentEntities[0].ContentMetadata.ImageMime, "image/webp")
			testutil.AssertEqual(t, "Image type not persisted for generate process", sm.SiteContentEntities[0].ContentMetadata.Url, "/basic-post/")
		})

	}
}

// Isolated only to the markdown content to html conversion
func TestContentConversion(t *testing.T) {

	tests := []struct {
		name     string
		fileName string
		fileData []byte

		want []byte
	}{
		{
			name: "Should Convert To Basic Text",

			fileName: "rootpath/fakepostloc/2026-06-01-basic_post.md",
			fileData: []byte("---\ntitle: Text\nimage: /yee/epic/image.webp---\ntest"),

			want: []byte("<p>test</p>\n"),
		},
		{
			name: "Should Convert To Basic Markdown",

			fileName: "rootpath/fakepostloc/2026-06-01-basic_post.md",
			fileData: []byte("---\ntitle: Markdown\nimage: /yee/epic/image.webp\n---\n# One\n## Two\n### Three\nTesting"),

			want: []byte("<h1 id=\"one\">One</h1>\n<h2 id=\"two\">Two</h2>\n<h3 id=\"three\">Three</h3>\n<p>Testing</p>\n"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {

			ctx := source.CreateDefaultContext("rootpath")
			ctx.PostInputDir = "fakepostloc"

			store, _ := testutil.NewFakeStorage(fstest.MapFS{test.fileName: &fstest.MapFile{Data: test.fileData}})
			conv, sm, err := createTestData(ctx, store)
			if err != nil {
				t.Fatal("test failed")
			}

			content, err := conv.ToContent(test.fileData, sm.SiteContentEntities[0], sm)
			if err != nil {
				t.Fatal("learning before refactoring")
			}
			if !bytes.Equal(test.want, content) {
				t.Errorf("invalid conversion. Strings: \nwnt: %s\ngot: %s \nBytes: \nwnt: %x\ngot: %x ", []byte(test.want), []byte(content), test.want, content)
			}
			if len(content) == 0 {
				t.Error("no conversion")
			}
		})
	}
}

func TestValuesTemplateFunc(t *testing.T) {

	t.Run("Values Template Func", func(t *testing.T) {

		tr := TemplateRenderer{}

		components := make(map[string][]byte)
		placeholderData := make(map[string][]byte)

		components["blah.html"] = []byte("<div><p>Name: {{.name}}, LastName: {{.LastName}}</div>")

		if err := tr.Load(components, nil); err != nil {
			t.Errorf("failed to load components for templating test: %v", err)
		}

		content := "<html><body>{{template \"blah.html\" (values \"name\" \"Jim\" \"LastName\" \"Bean\")}}</body></html>"

		out, err := tr.Render(placeholderData, content)
		if err != nil {
			t.Errorf("failed to test value function, test page did not render %v", err)
		}

		testutil.AssertEqual(t, "output must apply values to template", string(out), "<html><body><div><p>Name: Jim, LastName: Bean</div></body></html>")
	})
}

func createTestData(ctx *config.SiteContext, store testutil.FakeStorage) (*converter, *source.SiteMetadata, error) {

	fr := &TemplateRenderer{}
	err := fr.Load(ctx.ComponentMap, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load templater for test %w", err)
	}

	conv := NewConverter(ctx, *NewMarkdown(ctx), fr)
	ml := source.NewMetadata(ctx, store)
	sm, err := ml.LoadMetadata(ctx.SiteRoot)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load metadata for test: %w", err)
	}

	return conv, sm, nil
}
