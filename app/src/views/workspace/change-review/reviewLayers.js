export const REVIEW_LAYERS = [
  { id: "tests", label: "Tests" },
  { id: "dependencies", label: "Dependencies" },
  { id: "tooling", label: "Tooling" },
  { id: "docs", label: "Docs" },
  { id: "generatedMechanical", label: "Generated / mechanical" },
  { id: "otherChanges", label: "Other changes" },
];

export const ALL_REVIEW_LAYER_IDS = REVIEW_LAYERS.map(({ id }) => id);
