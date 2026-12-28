package templates

import (
	"bytes"
	"html/template"
	"strings"
	"testing"
)

func TestUsageDocumentation(t *testing.T) {
	tmpl, err := template.ParseGlob("*.html.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	var page bytes.Buffer
	if err := tmpl.ExecuteTemplate(&page, "main-page.html.tmpl", nil); err != nil {
		t.Fatal(err)
	}
	html := page.String()
	for _, value := range []string{
		`id="usage"`,
		`href="#usage"`,
		"Non-interactive builds",
		"gini build --name my-project --username my-user",
		"gini build --name my-api --username my-user --docker --dbs postgres,redis --brokers rabbitmq --nix",
		`<th scope="row"><code>--databases</code> / <code>--dbs</code></th>`,
		"gini b -n my-app -u my-user -d --nix-compat",
		"gini build --help",
		"Existing directories are not overwritten.",
	} {
		if !strings.Contains(html, value) {
			t.Errorf("missing documentation: %s", value)
		}
	}
	for _, flag := range []string{"--name", "--username", "--docker", "--brokers", "--nix", "--nix-compat"} {
		if !strings.Contains(html, `<th scope="row"><code>`+flag+`</code></th>`) {
			t.Errorf("missing flag reference: %s", flag)
		}
	}
}
