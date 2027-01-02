package swag

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSpec_InstanceName(t *testing.T) {
	type fields struct {
		Version          string
		Host             string
		BasePath         string
		Schemes          []string
		Title            string
		Description      string
		InfoInstanceName string
		SwaggerTemplate  string
	}

	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "TestInstanceNameCorrect",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName1",
			},
			want: "TestInstanceName1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Spec{
				Version:          tt.fields.Version,
				Host:             tt.fields.Host,
				BasePath:         tt.fields.BasePath,
				Schemes:          tt.fields.Schemes,
				Title:            tt.fields.Title,
				Description:      tt.fields.Description,
				InfoInstanceName: tt.fields.InfoInstanceName,
				SwaggerTemplate:  tt.fields.SwaggerTemplate,
			}

			assert.Equal(t, tt.want, doc.InstanceName())
		})
	}
}

func TestSpec_ReadDoc(t *testing.T) {
	type fields struct {
		Version          string
		Host             string
		BasePath         string
		Schemes          []string
		Title            string
		Description      string
		InfoInstanceName string
		SwaggerTemplate  string
		LeftDelim        string
		RightDelim       string
	}

	tests := []struct {
		name   string
		fields fields
		want   string
	}{
		{
			name: "TestReadDocCorrect",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName",
				SwaggerTemplate: `{
			"swagger": "2.0",
			"info": {
				"description": "{{escape .Description}}",
				"title": "{{.Title}}",
				"version": "{{.Version}}"
			},
			"host": "{{.Host}}",
			"basePath": "{{.BasePath}}",
		}`,
			},
			want: "{" +
				"\n\t\t\t\"swagger\": \"2.0\"," +
				"\n\t\t\t\"info\": {" +
				"\n\t\t\t\t\"description\": \"\",\n\t\t\t\t\"" +
				"title\": \"\"," +
				"\n\t\t\t\t\"version\": \"1.0\"" +
				"\n\t\t\t}," +
				"\n\t\t\t\"host\": \"localhost:8080\"," +
				"\n\t\t\t\"basePath\": \"/\"," +
				"\n\t\t}",
		},
		{
			name: "TestReadDocMarshalTrigger",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName",
				SwaggerTemplate:  "{{ marshal .Version }}",
			},
			want: "\"1.0\"",
		},
		{
			name: "TestReadDocParseError",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName",
				SwaggerTemplate:  "{{ ..Version }}",
			},
			want: "{{ ..Version }}",
		},
		{
			name: "TestReadDocExecuteError",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName",
				SwaggerTemplate:  "{{ .Schemesa }}",
			},
			want: "{{ .Schemesa }}",
		},
		{
			name: "TestReadDocCustomDelims",
			fields: fields{
				Version:          "1.0",
				Host:             "localhost:8080",
				BasePath:         "/",
				InfoInstanceName: "TestInstanceName",
				SwaggerTemplate: `{
			"swagger": "2.0",
			"info": {
				"description": "{%escape .Description%}",
				"title": "{%.Title%}",
				"version": "{%.Version%}"
			},
			"host": "{%.Host%}",
			"basePath": "{%.BasePath%}",
		}`,
				LeftDelim:  "{%",
				RightDelim: "%}",
			},
			want: "{" +
				"\n\t\t\t\"swagger\": \"2.0\"," +
				"\n\t\t\t\"info\": {" +
				"\n\t\t\t\t\"description\": \"\",\n\t\t\t\t\"" +
				"title\": \"\"," +
				"\n\t\t\t\t\"version\": \"1.0\"" +
				"\n\t\t\t}," +
				"\n\t\t\t\"host\": \"localhost:8080\"," +
				"\n\t\t\t\"basePath\": \"/\"," +
				"\n\t\t}",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			doc := Spec{
				Version:          tt.fields.Version,
				Host:             tt.fields.Host,
				BasePath:         tt.fields.BasePath,
				Schemes:          tt.fields.Schemes,
				Title:            tt.fields.Title,
				Description:      tt.fields.Description,
				InfoInstanceName: tt.fields.InfoInstanceName,
				SwaggerTemplate:  tt.fields.SwaggerTemplate,
				LeftDelim:        tt.fields.LeftDelim,
				RightDelim:       tt.fields.RightDelim,
			}

			assert.Equal(t, tt.want, doc.ReadDoc())
		})
	}
}

func TestSpec_ReadDocDoesNotMutateDescription(t *testing.T) {
	t.Run("escaped description template", func(t *testing.T) {
		doc := Spec{
			Description:     "line 1\nline 2\t\"quoted\"",
			SwaggerTemplate: `{"description":"{{escape .Description}}"}`,
		}

		want := `{"description":"line 1\nline 2\t\"quoted\""}`
		assert.Equal(t, want, doc.ReadDoc())
		assert.Equal(t, "line 1\nline 2\t\"quoted\"", doc.Description)
		assert.Equal(t, want, doc.ReadDoc())
		assert.Equal(t, "line 1\nline 2\t\"quoted\"", doc.Description)
	})

	t.Run("raw description template", func(t *testing.T) {
		doc := Spec{
			Description:     "first\nsecond",
			SwaggerTemplate: `{"description":"{{.Description}}"}`,
		}

		want := `{"description":"first\nsecond"}`
		assert.Equal(t, want, doc.ReadDoc())
		assert.Equal(t, "first\nsecond", doc.Description)
	})
}

func TestSpec_ReadDocConcurrent(t *testing.T) {
	const (
		instanceName = "test_concurrent_readdoc"
		goroutines   = 16
		iterations   = 50
	)

	doc := &Spec{
		Version:          "1.0",
		Host:             "localhost:8080",
		BasePath:         "/api",
		Schemes:          []string{"https"},
		Title:            "Concurrent API",
		Description:      "line 1\nline 2",
		InfoInstanceName: instanceName,
		SwaggerTemplate:  `{"schemes":{{marshal .Schemes}},"title":"{{.Title}}","description":"{{escape .Description}}","version":"{{.Version}}"}`,
	}

	Register(instanceName, doc)
	t.Cleanup(func() {
		swaggerMu.Lock()
		delete(swags, instanceName)
		swaggerMu.Unlock()
	})

	want := `{"schemes":["https"],"title":"Concurrent API","description":"line 1\nline 2","version":"1.0"}`

	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, goroutines*iterations)
	mismatches := make(chan string, goroutines*iterations)

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < iterations; j++ {
				got, err := ReadDoc(instanceName)
				if err != nil {
					errs <- err
					return
				}
				if got != want {
					mismatches <- got
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()
	close(errs)
	close(mismatches)

	for err := range errs {
		require.NoError(t, err)
	}
	for got := range mismatches {
		assert.Equal(t, want, got)
	}
	assert.Equal(t, "line 1\nline 2", doc.Description)
}
