const TARGETING_KEY_HEADER = "x-targeting-key";

export function setTargetingKeyHeader(
  targetingKey: string
): Record<string, string> {
  return {
    [TARGETING_KEY_HEADER]: targetingKey,
  };
}
