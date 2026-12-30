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
		"gini build --name my-api --username my-user --dbs psql,rd --mbs rmq --nix",
		`<th scope="row"><code>--databases</code> / <code>--dbs</code></th>`,
		`<th scope="row"><code>--brokers</code> / <code>--mbs</code></th>`,
		"gini b -n my-app -u my-user -c",
		"Selecting any database or broker automatically generates the Dockerfile and Docker Compose.",
		"Without services, non-interactive builds do not generate Docker files.",
		"Database and message broker aliases",
		`<td><code>postgres</code>, <code>postgresql</code>, <code>psql</code></td>`,
		`<td><code>mysql</code>, <code>msql</code></td>`,
		`<td><code>sqlserver</code>, <code>mssql</code></td>`,
		`<td><code>mongo</code>, <code>mongodb</code>, <code>mdb</code></td>`,
		`<td><code>redis</code>, <code>rd</code></td>`,
		`<td><code>rabbitmq</code>, <code>rmq</code></td>`,
		`<td><code>kafka</code>, <code>kfk</code></td>`,
		`<td><code>-x</code></td>`,
		`<td><code>-c</code></td>`,
		"gini build --help",
		"Existing directories are not overwritten.",
	} {
		if !strings.Contains(html, value) {
			t.Errorf("missing documentation: %s", value)
		}
	}
	for _, flag := range []string{"--name", "--username", "--nix", "--nix-compat"} {
		if !strings.Contains(html, `<th scope="row"><code>`+flag+`</code></th>`) {
			t.Errorf("missing flag reference: %s", flag)
		}
	}
	for _, removed := range []string{"--docker", `<code>-d</code>`, " -d --nix-compat"} {
		if strings.Contains(html, removed) {
			t.Errorf("obsolete Docker flag documentation: %s", removed)
		}
	}
}
