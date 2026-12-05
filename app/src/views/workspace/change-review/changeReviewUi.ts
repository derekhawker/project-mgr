import { invokeCommand } from "../../../services/commandContract.ts";

export function loadChangeReview(invoke, ownerType, ownerId, ticketFilename) {
  return invokeCommand(invoke, "change_review_load", {
    request: {
      ownerType,
      ownerId,
      ...(ticketFilename ? { ticketFilename } : {}),
    },
  });
}

export function loadChangeReviewRules(invoke, workspaceId) {
  return invokeCommand(invoke, "change_review_rules_get", {
    request: { workspaceId },
  });
}

export function acceptChangeReviewRules(invoke, rules) {
  return invokeCommand(invoke, "change_review_rules_accept", {
    request: rules,
  });
}

export function discoverChangeReviewRules(invoke, workspaceId) {
  return invokeCommand(invoke, "change_review_rules_discover", {
    request: { workspaceId },
  });
}

export function setChangeReviewPathOverride(invoke, request) {
  return invokeCommand(invoke, "change_review_override_set", { request });
}

export function loadFullDiff(
  invoke,
  ownerType,
  ownerId,
  repositoryId,
  path,
  ticketFilename,
) {
  return invokeCommand(invoke, "change_review_full_diff", {
    request: {
      ownerType,
      ownerId,
      repositoryId,
      path,
      ...(ticketFilename ? { ticketFilename } : {}),
    },
  });
}

export function setChangeReviewFileViewed(
  invoke,
  ownerType,
  ownerId,
  repositoryId,
  path,
  viewed,
  ticketFilename,
) {
  return invokeCommand(invoke, "change_review_file_viewed_set", {
    request: {
      ownerType,
      ownerId,
      repositoryId,
      path,
      viewed,
      ...(ticketFilename ? { ticketFilename } : {}),
    },
  });
}
