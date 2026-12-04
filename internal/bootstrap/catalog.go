// Package bootstrap downloads lab sources and publishes isolated workspaces.
package bootstrap

import "fmt"

// Repository is maintainer configuration, not a per-invocation source override.
// Tag takes precedence over Branch; an empty Branch defaults to main.
// APIURL and ArchiveURL are optional test overrides, not user configuration.
type Repository struct {
	Origin     string `json:"origin"`
	Branch     string `json:"branch,omitempty"`
	Tag        string `json:"tag,omitempty"`
	APIURL     string `json:"-"`
	ArchiveURL string `json:"-"`
}

// DefaultRepository follows the repository explicitly selected by the user.
var DefaultRepository = Repository{
	Origin: "https://github.com/davidvonthenen/labs-mirror",
	Branch: "rename-agenticrag-to-agenticmoe",
	Tag:    "", // e.g. "v1.0.0"; takes priority over Branch when set.
}

type Lab struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SourcePath  string `json:"source_path"`
}

func Catalog() []Lab {
	return []Lab{
		{ID: "rag-retrieval", Name: "RAG Retrieval", Description: "Compare vector, keyword, and hybrid search in OpenSearch. Add metadata filters, reranking, governance, and operational checks to a RAG application.", SourcePath: "rag-retrieval"},
		{ID: "agentic-moe", Name: "Agentic MoE", Description: "Build news and financial specialists, connect live tools through MCP, and route requests through an orchestrator with evidence and audit trails.", SourcePath: "agentic-moe"},
	}
}

func Lookup(id string) (Lab, error) {
	for _, lab := range Catalog() {
		if lab.ID == id {
			return lab, nil
		}
	}
	return Lab{}, fmt.Errorf("unknown lab %q; run insta lab list", id)
}
