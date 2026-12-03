export const REVIEW_LAYERS = [
  { id: "sourceCode", label: "Source code" },
  { id: "tests", label: "Tests" },
  { id: "dependencies", label: "Dependencies" },
  { id: "tooling", label: "Tooling" },
  { id: "docs", label: "Docs" },
  { id: "generatedMechanical", label: "Generated / mechanical" },
  { id: "otherChanges", label: "Other changes" },
];

export const ALL_REVIEW_LAYER_IDS = REVIEW_LAYERS.map(({ id }) => id);

export function reviewLayersForFile(file) {
  return file.layers ?? ["otherChanges"];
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
  const firstPopulated = REVIEW_LAYERS.find(({ id }) => counts[id] > 0);
  return firstPopulated ? [firstPopulated.id] : [];
}

export function effectiveReviewLayers(requested, counts) {
  const legacyDefault = ALL_REVIEW_LAYER_IDS.filter(
    (id) => id !== "sourceCode",
  );
  const isLegacyDefault =
    requested?.length === legacyDefault.length &&
    legacyDefault.every((id) => requested.includes(id));
  if (isLegacyDefault) return defaultReviewLayers(counts);
  const populated = [...new Set(requested || [])].filter(
    (id) => Object.hasOwn(counts, id) && counts[id] > 0,
  );
  return populated.length ? populated : defaultReviewLayers(counts);
}
