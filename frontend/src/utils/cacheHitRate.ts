export function cacheHitRate(input = 0, read = 0, creation = 0): number {
  const promptTokens = input + read + creation
  return promptTokens > 0 ? (read / promptTokens) * 100 : 0
}
