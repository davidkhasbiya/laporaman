import type { ProfileRole } from "./profiles";

export function hasInvestigatorAccess(role: ProfileRole) {
  return role === "investigator";
}

export function hasCommunityAccess(role: ProfileRole) {
  return role === "masyarakat";
}
