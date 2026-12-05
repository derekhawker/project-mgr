export const REVIEW_LAYERS = [
  { id: "lockfiles", label: "Lockfiles" },
  { id: "generated", label: "Generated" },
  { id: "dataFixtures", label: "Data / fixtures" },
  { id: "tests", label: "Tests" },
  { id: "agentAssets", label: "Agent assets" },
  { id: "docs", label: "Docs" },
  { id: "configCi", label: "Config / CI" },
  { id: "dependencies", label: "Dependencies" },
  { id: "sourceCode", label: "Source code" },
  { id: "otherChanges", label: "Other changes" },
];

export const ALL_REVIEW_LAYER_IDS = REVIEW_LAYERS.map(({ id }) => id);
export const DISPLAY_REVIEW_LAYERS = [...REVIEW_LAYERS].sort((a, b) =>
  a.label.localeCompare(b.label),
);

export function reviewLayersForFile(file) {
  return file.layers?.length ? [file.layers[0]] : ["otherChanges"];
}

export function countReviewLayerFiles(repositories) {
  const counts = Object.fromEntries(REVIEW_LAYERS.map(({ id }) => [id, 0]));
  for (const repository of repositories || []) {
    for (const file of repository.files || []) {
      for (const id of new Set(reviewLayersForFile(file))) {
        if (Object.hasOwn(counts, id)) counts[id]++;
      }
    }
  }
  return counts;
}

export function defaultReviewLayers(counts) {
  if (counts.sourceCode > 0) return ["sourceCode"];
  const firstPopulated = DISPLAY_REVIEW_LAYERS.find(({ id }) => counts[id] > 0);
  return firstPopulated ? [firstPopulated.id] : [];
}

export function effectiveReviewLayers(requested, counts) {
  const legacyDefault = [
    "tests",
    "dependencies",
    "tooling",
    "docs",
    "generatedMechanical",
    "otherChanges",
  ];
  const isLegacyDefault =
    requested?.length === legacyDefault.length &&
    legacyDefault.every((id) => requested.includes(id));
  if (isLegacyDefault) return defaultReviewLayers(counts);
  const populated = [...new Set(requested || [])].filter(
    (id) => Object.hasOwn(counts, id) && counts[id] > 0,
  );
  return populated.length ? populated : defaultReviewLayers(counts);
}
