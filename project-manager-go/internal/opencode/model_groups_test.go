package opencode

import (
	"fmt"
	"strings"
	"testing"
)

func TestGroupModelCatalogSortsProvidersCompaniesAndModels(t *testing.T) {
	catalog := []ModelCatalogEntry{
		{ProviderID: "openrouter", ID: "~anthropic/claude-latest", Name: "zeta", Enabled: true},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true},
		{ProviderID: "openrouter", ID: "google/gemini-b", Name: "same", Enabled: true},
		{ProviderID: "openai", ID: "gpt-5", Name: "gpt-5", Enabled: true},
		{ProviderID: "openai", ID: "shared-model", Name: "Shared Model", Enabled: true},
		{ProviderID: "openrouter", ID: "openai/shared-model", Name: "Shared Model", Enabled: true},
		{ProviderID: "openrouter", ID: "meta-llama/llama-3", Name: "LLama", Enabled: true},
		{ProviderID: "openrouter", ID: "meta/llama-2", Name: "llama2", Enabled: true},
		{ProviderID: "openrouter", ID: "bytedance-seed/seed", Name: "Seed", Enabled: true},
		{ProviderID: "openrouter", ID: "bytedance/dance", Name: "Dance", Enabled: true},
		{ProviderID: "openrouter", ID: "z-ai/glm", Name: "GLM", Enabled: true},
		{ProviderID: "openrouter", ID: "openrouter/auto", Name: "Auto", Enabled: true},
		{ProviderID: "openrouter", ID: "anthropic/claude-a", Name: "Claude A", Enabled: true},
		{ProviderID: "openrouter", ID: "acme-labs/widget", Name: "Widget", Enabled: true},
		{ProviderID: "openrouter", ID: "google/gemini-a", Name: "Same", Enabled: true},
	}

	groups := GroupModelCatalog(catalog)
	wantLabels := []string{
		"OpenAI",
		"OpenCode",
		"OpenRouter",
		"OpenRouter · Acme Labs",
		"OpenRouter · Anthropic",
		"OpenRouter · ByteDance",
		"OpenRouter · Google",
		"OpenRouter · Meta",
		"OpenRouter · OpenAI",
		"OpenRouter · Z.ai",
	}
	if len(groups) != len(wantLabels) {
		t.Fatalf("group count = %d, want %d: %+v", len(groups), len(wantLabels), groups)
	}
	for index, want := range wantLabels {
		if groups[index].Label != want {
			t.Fatalf("group %d label = %q, want %q (all: %+v)", index, groups[index].Label, want, groups)
		}
	}
	wantKeys := map[string]bool{
		"openai/openai":         true,
		"opencode/opencode":     true,
		"openrouter/openrouter": true,
		"openrouter/anthropic":  true,
		"openrouter/google":     true,
		"openrouter/meta":       true,
		"openrouter/openai":     true,
		"openrouter/bytedance":  true,
		"openrouter/z-ai":       true,
	}
	seen := map[string]bool{}
	for _, group := range groups {
		if seen[group.Key] {
			t.Fatalf("duplicate group key %q", group.Key)
		}
		seen[group.Key] = true
		if !wantKeys[group.Key] && !strings.HasPrefix(group.Key, "openrouter/acme-labs") {
			t.Fatalf("unexpected group key %q", group.Key)
		}
	}
	for key := range wantKeys {
		if !seen[key] {
			t.Fatalf("missing group key %q; got groups %+v", key, groups)
		}
	}

	mustGroup := func(key string) ModelGroup {
		t.Helper()
		for _, group := range groups {
			if group.Key == key {
				return group
			}
		}
		t.Fatalf("missing group %q", key)
		return ModelGroup{}
	}
	if got := mustGroup("openrouter/google"); got.Company != "google" || len(got.Models) != 2 {
		t.Fatalf("google group = %+v, want company google with two normalized entries", got)
	}
	googleModels := mustGroup("openrouter/google").Models
	if googleModels[0].Name != "Same" || googleModels[0].ID != "google/gemini-a" ||
		googleModels[1].Name != "same" || googleModels[1].ID != "google/gemini-b" {
		t.Fatalf("google model order = %+v, want case-insensitive name then ID tie-break", googleModels)
	}
	anthropicModels := mustGroup("openrouter/anthropic").Models
	if len(anthropicModels) != 2 || anthropicModels[0].Name != "Claude A" || anthropicModels[1].Name != "zeta" {
		t.Fatalf("anthropic models = %+v, want ~-alias merged and sorted by display name", anthropicModels)
	}
	metaModels := mustGroup("openrouter/meta").Models
	if len(metaModels) != 2 || metaModels[0].Name != "LLama" || metaModels[1].Name != "llama2" {
		t.Fatalf("meta models = %+v, want meta-llama merged into meta", metaModels)
	}
	bytedanceModels := mustGroup("openrouter/bytedance").Models
	if len(bytedanceModels) != 2 || bytedanceModels[0].Name != "Dance" || bytedanceModels[1].Name != "Seed" {
		t.Fatalf("bytedance models = %+v, want bytedance-seed merged into bytedance", bytedanceModels)
	}
	openAIModels := mustGroup("openai/openai").Models
	if len(openAIModels) != 2 || openAIModels[0].Name != "gpt-5" || openAIModels[1].Name != "Shared Model" {
		t.Fatalf("OpenAI direct models = %+v, want sorted models", openAIModels)
	}
	openRouterOpenAIModels := mustGroup("openrouter/openai").Models
	if len(openRouterOpenAIModels) != 1 || openRouterOpenAIModels[0].Name != "Shared Model" ||
		openRouterOpenAIModels[0].ID != "openai/shared-model" {
		t.Fatalf("OpenRouter OpenAI models = %+v, want duplicate retained under provider-company key", openRouterOpenAIModels)
	}

	total := 0
	for _, group := range groups {
		total += len(group.Models)
	}
	if total != len(catalog) {
		t.Fatalf("grouped model count = %d, want all %d catalog entries retained", total, len(catalog))
	}
	if got := mustGroup("openrouter/openrouter").Label; got != "OpenRouter" {
		t.Fatalf("openrouter own prefix label = %q, want OpenRouter without duplication", got)
	}
	if got := mustGroup("openrouter/acme-labs").Label; got != "OpenRouter · Acme Labs" {
		t.Fatalf("unknown company label = %q, want humanized fallback", got)
	}
}

func TestGroupModelCatalogLiveShapeYieldsFiftyFiveUniqueKeys(t *testing.T) {
	catalog := []ModelCatalogEntry{
		{ProviderID: "openai", ID: "gpt-5", Name: "GPT-5", Enabled: true},
		{ProviderID: "opencode", ID: "qwen-free", Name: "Qwen Free", Enabled: true},
	}
	companies := []string{
		"anthropic", "google", "meta", "bytedance", "z-ai", "openai",
		"openrouter", "qwen", "deepseek", "mistralai",
	}
	for index := 0; len(companies) < 53; index++ {
		companies = append(companies, fmt.Sprintf("vendor-%02d", index))
	}
	for _, company := range companies {
		catalog = append(catalog, ModelCatalogEntry{
			ProviderID: "openrouter", ID: company + "/model", Name: company + " model", Enabled: true,
		})
	}
	catalog = append(catalog,
		ModelCatalogEntry{ProviderID: "openrouter", ID: "~google/gemini-latest", Name: "Gemini Latest", Enabled: true},
		ModelCatalogEntry{ProviderID: "openrouter", ID: "meta-llama/llama-latest", Name: "Llama Latest", Enabled: true},
		ModelCatalogEntry{ProviderID: "openrouter", ID: "bytedance-seed/seed-latest", Name: "Seed Latest", Enabled: true},
	)

	groups := GroupModelCatalog(catalog)
	if len(groups) != 55 {
		t.Fatalf("group count = %d, want 55 keys from 53 OpenRouter companies plus OpenAI and OpenCode", len(groups))
	}
	keys := map[string]bool{}
	providerCounts := map[string]int{}
	modelCount := 0
	for _, group := range groups {
		if keys[group.Key] {
			t.Fatalf("duplicate key %q", group.Key)
		}
		keys[group.Key] = true
		providerCounts[group.Provider]++
		modelCount += len(group.Models)
		if strings.Contains(group.Key, "~") || strings.Contains(group.Key, "meta-llama") ||
			strings.Contains(group.Key, "bytedance-seed") {
			t.Fatalf("group key %q was not normalized", group.Key)
		}
	}
	if providerCounts["openai"] != 1 || providerCounts["opencode"] != 1 || providerCounts["openrouter"] != 53 {
		t.Fatalf("provider group counts = %v, want openai=1 opencode=1 openrouter=53", providerCounts)
	}
	if modelCount != len(catalog) {
		t.Fatalf("grouped model count = %d, want %d", modelCount, len(catalog))
	}
	for _, key := range []string{
		"openai/openai", "opencode/opencode", "openrouter/google",
		"openrouter/anthropic", "openrouter/meta", "openrouter/bytedance",
	} {
		if !keys[key] {
			t.Fatalf("missing expected key %q", key)
		}
	}
}
