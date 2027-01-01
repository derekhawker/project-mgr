package opencode

import (
	"sort"
	"strings"
	"unicode"
)

// ModelGroup is one provider-company section in the model selector. Key is
// unique across groups and stays stable when the provider or company slug is
// normalized (for example, OpenRouter's ~aliases and meta-llama alias).
type ModelGroup struct {
	Key      string
	Provider string
	Company  string
	Label    string
	Models   []ModelCatalogEntry
}

// GroupModelCatalog groups catalog entries into flat provider-company
// sections. Providers and companies sort alphabetically by friendly display
// name, and models sort case-insensitively by display name with the model ID
// as a tie-break. Entries are never merged across groups, so models with the
// same name under different providers keep distinct option values.
func GroupModelCatalog(catalog []ModelCatalogEntry) []ModelGroup {
	byKey := make(map[string]*ModelGroup)
	for _, entry := range catalog {
		provider := normalizeModelProvider(entry.ProviderID)
		company := modelCompanySlug(provider, entry.ID)
		key := provider + "/" + company
		group := byKey[key]
		if group == nil {
			group = &ModelGroup{
				Key:      key,
				Provider: provider,
				Company:  company,
				Label:    modelGroupLabel(provider, company),
			}
			byKey[key] = group
		}
		group.Models = append(group.Models, entry)
	}

	groups := make([]ModelGroup, 0, len(byKey))
	for _, group := range byKey {
		sort.SliceStable(group.Models, func(i, j int) bool {
			return modelCatalogEntryLess(group.Models[i], group.Models[j])
		})
		groups = append(groups, *group)
	}
	sort.SliceStable(groups, func(i, j int) bool {
		leftProvider := strings.ToLower(modelCompanyDisplayName(groups[i].Provider))
		rightProvider := strings.ToLower(modelCompanyDisplayName(groups[j].Provider))
		if leftProvider != rightProvider {
			return leftProvider < rightProvider
		}
		if groups[i].Provider != groups[j].Provider {
			return groups[i].Provider < groups[j].Provider
		}
		leftLabel := strings.ToLower(groups[i].Label)
		rightLabel := strings.ToLower(groups[j].Label)
		if leftLabel != rightLabel {
			return leftLabel < rightLabel
		}
		if groups[i].Label != groups[j].Label {
			return groups[i].Label < groups[j].Label
		}
		return groups[i].Key < groups[j].Key
	})
	return groups
}

func normalizeModelProvider(providerID string) string {
	provider := strings.ToLower(strings.TrimSpace(providerID))
	if provider == "" {
		return "unknown"
	}
	return provider
}

func modelCompanySlug(provider, modelID string) string {
	if provider != "openrouter" {
		return provider
	}
	company := provider
	if prefix, _, found := strings.Cut(strings.TrimSpace(modelID), "/"); found {
		prefix = strings.TrimLeft(strings.TrimSpace(prefix), "~")
		if normalized := strings.ToLower(prefix); normalized != "" {
			company = normalized
		}
	}
	switch company {
	case "meta-llama":
		return "meta"
	case "bytedance-seed":
		return "bytedance"
	default:
		return company
	}
}

func modelGroupLabel(provider, company string) string {
	providerLabel := modelCompanyDisplayName(provider)
	if provider == "openrouter" && company != "openrouter" {
		return providerLabel + " · " + modelCompanyDisplayName(company)
	}
	return providerLabel
}

func modelCatalogEntryLess(left, right ModelCatalogEntry) bool {
	leftName := strings.ToLower(strings.TrimSpace(left.Name))
	if leftName == "" {
		leftName = strings.ToLower(left.ID)
	}
	rightName := strings.ToLower(strings.TrimSpace(right.Name))
	if rightName == "" {
		rightName = strings.ToLower(right.ID)
	}
	if leftName != rightName {
		return leftName < rightName
	}
	leftID := strings.ToLower(left.ID)
	rightID := strings.ToLower(right.ID)
	if leftID != rightID {
		return leftID < rightID
	}
	if left.ID != right.ID {
		return left.ID < right.ID
	}
	leftProvider := strings.ToLower(left.ProviderID)
	rightProvider := strings.ToLower(right.ProviderID)
	if leftProvider != rightProvider {
		return leftProvider < rightProvider
	}
	return left.ProviderID < right.ProviderID
}

var modelCompanyDisplayNames = map[string]string{
	"acme-ai":               "Acme AI",
	"agentica-org":          "Agentica",
	"ai21":                  "AI21",
	"aion-labs":             "Aion Labs",
	"alibaba":               "Alibaba",
	"amazon":                "Amazon",
	"anthropic":             "Anthropic",
	"arcee-ai":              "Arcee AI",
	"baidu":                 "Baidu",
	"bytedance":             "ByteDance",
	"cognitivecomputations": "Cognitive Computations",
	"cohere":                "Cohere",
	"deepseek":              "DeepSeek",
	"elorian":               "Elorian",
	"google":                "Google",
	"gryphe":                "Gryphe",
	"ibm-granite":           "IBM Granite",
	"inception":             "Inception",
	"inclusionai":           "Inclusion AI",
	"inference-net":         "Inference Net",
	"juice":                 "Juice",
	"kt":                    "KT",
	"liquid":                "Liquid",
	"llamaindex":            "LlamaIndex",
	"meta":                  "Meta",
	"microsoft":             "Microsoft",
	"minimax":               "MiniMax",
	"mistral":               "Mistral",
	"mistralai":             "Mistral AI",
	"moonshotai":            "Moonshot AI",
	"morph":                 "Morph",
	"motif-technologies":    "Motif Technologies",
	"nex-agi":               "Nex AGI",
	"nousresearch":          "Nous Research",
	"nvidia":                "NVIDIA",
	"openai":                "OpenAI",
	"opencode":              "OpenCode",
	"openrouter":            "OpenRouter",
	"particle-ai":           "Particle AI",
	"perceptron":            "Perceptron",
	"perplexity":            "Perplexity",
	"prime-intellect":       "Prime Intellect",
	"prism-ml":              "Prism ML",
	"qwen":                  "Qwen",
	"radixark":              "RadixArk",
	"recursive":             "Recursive",
	"reflection":            "Reflection",
	"rekaai":                "Reka AI",
	"relace":                "Relace",
	"ricursiveai":           "Ricursive AI",
	"sakana":                "Sakana AI",
	"sao10k":                "Sao10K",
	"scaledown":             "ScaleDown",
	"stepfun":               "StepFun",
	"subquadratic":          "Subquadratic",
	"tencent":               "Tencent",
	"thedrummer":            "TheDrummer",
	"thinkingmachines":      "Thinking Machines",
	"tngtech":               "TNG Tech",
	"upstage":               "Upstage",
	"writer":                "Writer",
	"x-ai":                  "xAI",
	"xiaomi":                "Xiaomi",
	"z-ai":                  "Z.ai",
	"zhipu":                 "Zhipu",
}

func modelCompanyDisplayName(slug string) string {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if name, ok := modelCompanyDisplayNames[slug]; ok {
		return name
	}
	if slug == "" {
		return "Unknown"
	}
	parts := strings.FieldsFunc(slug, func(r rune) bool {
		return r == '-' || r == '_' || unicode.IsSpace(r)
	})
	for i, part := range parts {
		runes := []rune(strings.ToLower(part))
		if len(runes) == 0 {
			continue
		}
		runes[0] = unicode.ToUpper(runes[0])
		parts[i] = string(runes)
	}
	if len(parts) == 0 {
		return slug
	}
	return strings.Join(parts, " ")
}
