// Command gen makes the OpenAPI files apidocs embeds from the protos beside it. It needs buf, and
// is run by go generate.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// The generators, of the grpc-gateway release the services are built with.
const gateway = "github.com/grpc-ecosystem/grpc-gateway/v2/"
const gatewayVersion = "v2.35.0"

type object = map[string]any

func main() {
	log.SetFlags(0)
	tmp, err := os.MkdirTemp("", "apidocs")
	check(err)
	defer os.RemoveAll(tmp)

	install := exec.Command("go", "install", gateway+"protoc-gen-openapiv3@"+gatewayVersion, gateway+"openapiv3-merge@"+gatewayVersion)
	install.Env = append(os.Environ(), "GOBIN="+tmp, "GOFLAGS=-mod=mod")
	run(install)

	image := filepath.Join(tmp, "image.json")
	check(os.WriteFile(image, comments(run(exec.Command("buf", "build", "../cedana", "-o", "-#format=json"))), 0o600))
	config := object{
		"version": "v2",
		"managed": object{"enabled": true, "override": []object{{"file_option": "go_package_prefix", "value": "x"}}},
		"plugins": []object{{"local": filepath.Join(tmp, "protoc-gen-openapiv3"), "out": filepath.Join(tmp, "out")}},
	}
	template, err := json.Marshal(config)
	check(err)
	run(exec.Command("buf", "generate", image, "--template", string(template),
		"--path", "propagator", "--path", "tokenfactory", "--path", "cloud"))

	out := func(pattern string) []string {
		found, err := filepath.Glob(filepath.Join(tmp, "out", pattern))
		check(err)
		return found
	}
	merged := func(files []string) object {
		var doc object
		check(json.Unmarshal(run(exec.Command(filepath.Join(tmp, "openapiv3-merge"), files...)), &doc))
		return doc
	}
	write("cedana.json", merged(append(out("propagator/v1/*.json"), out("tokenfactory/v1/*.json")...)), page{
		title: "Cedana API",
		description: "The API of a Cedana cluster: its workloads, checkpoints, restores and policies.\n\n" +
			"A cluster's spoke serves it for that cluster, which it also answers for under the name `local`. " +
			"An organization's gateway serves it, at the address its people open the UI, for every cluster the organization enrolled.\n\n" +
			"Every call carries a bearer token. At a gateway it is an access key, which people create in the UI under Settings, or the token of a signed-in person. At a spoke it is the cluster's own: " +
			"a Kubernetes token (`kubectl create token <service account>`), a MUNGE credential on SLURM (`munge -s cedana-spoke`), which works once, " +
			"or a session on a single machine (`cedana machine session`).\n\n" +
			"```sh\ncurl \"$URL/v1/clusters\" -H \"Authorization: Bearer $TOKEN\"\n```\n\n" +
			"The spoke then checks what that user may do with the " +
			"cluster's own authorization, Kubernetes RBAC on the API group `cedana.ai` or Unix identity, and `GetAccess` lists it.\n\n" +
			"Lists come a page at a time: pass `nextPageToken` back as `pageToken`. An error is `{\"code\", \"message\", \"details\"}`, with a gRPC status code.",
		groups: [][]string{
			{"Cedana", "Clusters", "Workloads", "Checkpoints", "Operations", "Policies", "Releases", "Usage", "Telemetry"},
			{"Token Factory", "Models", "Contracts", "Consumers", "Traffic", "Fleet", "Training"},
		},
	})
	write("cloud.json", merged(out("cloud/v1/*.json")), page{
		title: "Cedana Cloud API",
		description: "What Cedana Cloud keeps of an organization: its people, their access keys, the clusters it enrolled, and their usage.\n\n" +
			"**Organizations** and **AccessKeys** are for the organization's people, with the token they are signed in to the UI with. " +
			"**Logins** is how a machine gets an access key of its own (`cedana login`). " +
			"The rest is what the clusters themselves call, with the credential they got when they enrolled, and a machine with its access key: Registry and Storage.",
		groups: [][]string{
			{"For people", "Organizations", "AccessKeys", "Logins"},
			{"For clusters", "Enrollment", "Reporting", "Registry", "Storage"},
		},
		tags: map[string]string{"Reporting_ListUsage": "Organizations"},
	})
}

// parameters says what a parameter most calls take is, where its field has no comment.
var parameters = map[string]string{
	"cluster":     "The cluster's id. At its own spoke, `local` too.",
	"pageSize":    "How many to answer at most: 100 when unset or over 500.",
	"pageToken":   "The `nextPageToken` of the page before; empty for the first.",
	"namespace":   "A Kubernetes namespace, a SLURM account, or a Unix user on a single machine.",
	"workloadId":  "The workload's id, as ListWorkloads gives it.",
	"operationId": "The operation's id.",
}

// page is what the protos do not say of an API.
type page struct {
	title, description string
	groups             [][]string        // the sidebar: a group's name, then its services. Others are left out
	tags               map[string]string // operation id -> the service to show it under instead of its own
}

func write(name string, doc object, p page) {
	doc["info"] = object{"title": p.title, "version": "v1", "description": p.description}
	doc["security"] = []object{{"token": []string{}}}
	doc["components"].(object)["securitySchemes"] = object{"token": object{"type": "http", "scheme": "bearer"}}

	var shown []string
	var groups []object
	for _, g := range p.groups {
		shown = append(shown, g[1:]...)
		groups = append(groups, object{"name": g[0], "tags": g[1:]})
	}
	doc["x-tagGroups"] = groups
	doc["tags"] = slices.DeleteFunc(doc["tags"].([]any), func(t any) bool {
		return !slices.Contains(shown, t.(object)["name"].(string))
	})

	paths := object{}
	for path, item := range doc["paths"].(object) {
		// A field of the request's body in the path reads as the name it ends with.
		plain := strings.ReplaceAll(path, "{policy.name}", "{name}")
		into, _ := paths[plain].(object)
		if into == nil {
			into = object{}
		}
		for method, op := range item.(object) {
			op := op.(object)
			if tag := p.tags[op["operationId"].(string)]; tag != "" {
				op["tags"] = []any{tag}
			}
			if !slices.Contains(shown, op["tags"].([]any)[0].(string)) {
				continue
			}
			for _, parameter := range list(op["parameters"]) {
				parameter := parameter.(object)
				if parameter["name"] == "policy.name" {
					parameter["name"] = "name"
				}
				text := parameters[parameter["name"].(string)]
				if strings.Contains(path, "/namespaces/{namespace}/") && parameter["name"] == "namespace" {
					text = "A Kubernetes namespace." // Token Factory's, which runs nowhere else
				}
				if parameter["description"] == nil && text != "" {
					parameter["description"] = text
				}
			}
			if op["summary"] == nil {
				log.Fatalf("%s has no comment to describe it by", op["operationId"])
			}
			// The comment's first sentence is the title, the rest its description.
			text := flow(op["summary"].(string))
			if more, ok := op["description"].(string); ok {
				text += "\n\n" + more
			}
			if strings.Contains(text, "Called without a token") {
				op["security"] = []object{}
			}
			title, rest, _ := strings.Cut(text, ". ")
			op["summary"] = strings.TrimSuffix(title, ".")
			delete(op, "description")
			if rest != "" {
				op["description"] = rest
			}
			into[method] = op
		}
		if len(into) > 0 {
			paths[plain] = into
		}
	}
	doc["paths"] = paths
	prune(doc)

	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", " ")
	check(enc.Encode(doc))
	check(os.WriteFile(name, b.Bytes(), 0o644))
}

// prune drops the schemas nothing shown refers to, such as those of the calls left out.
func prune(doc object) {
	schemas := doc["components"].(object)["schemas"].(object)
	used := object{}
	var visit func(v any)
	visit = func(v any) {
		switch v := v.(type) {
		case object:
			if ref, ok := v["$ref"].(string); ok {
				name := strings.TrimPrefix(ref, "#/components/schemas/")
				if _, seen := used[name]; !seen {
					used[name] = schemas[name]
					visit(schemas[name])
				}
			}
			for _, x := range v {
				visit(x)
			}
		case []any:
			for _, x := range v {
				visit(x)
			}
		}
	}
	visit(doc["paths"])
	doc["components"].(object)["schemas"] = used
}

// comments makes the comment after a field on its line the one that describes it, as this
// repository writes them: the generator reads only those above. Lines are joined, so that a comment
// flows as text.
func comments(image []byte) []byte {
	var doc object
	check(json.Unmarshal(image, &doc))
	for _, f := range doc["file"].([]any) {
		info, _ := f.(object)["sourceCodeInfo"].(object)
		for _, l := range list(info["location"]) {
			l := l.(object)
			above, _ := l["leadingComments"].(string)
			after, _ := l["trailingComments"].(string)
			if text := strings.TrimSpace(above + "\n" + after); text != "" {
				l["leadingComments"] = flow(text)
			}
		}
	}
	b, err := json.Marshal(doc)
	check(err)
	return b
}

// flow joins the lines of each paragraph.
func flow(text string) string {
	paragraphs := strings.Split(text, "\n\n")
	for i, p := range paragraphs {
		lines := strings.Split(p, "\n")
		for j := range lines {
			lines[j] = strings.TrimSpace(lines[j])
		}
		paragraphs[i] = strings.TrimSpace(strings.Join(lines, " "))
	}
	return strings.Join(paragraphs, "\n\n")
}

func list(v any) []any {
	l, _ := v.([]any)
	return l
}

func run(c *exec.Cmd) []byte {
	c.Stderr = os.Stderr
	out, err := c.Output()
	if err != nil {
		log.Fatal(fmt.Sprint(c.Args, ": ", err))
	}
	return out
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
