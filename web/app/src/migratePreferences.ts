// Restore only local display and listening preferences before the stores load.
// Never inherit a server URL, session, account or tracking identifier.
try {
  for (const key of [
    'nikomusic:player', 'nikomusic:lyrics', 'nikomusic:video-quality',
    'nikomusic:install-banner-dismissed', 'nikomusic:sleepTimer',
    'niko:taste:v1', 'niko:ai-discovery:v2',
  ]) {
    const value = localStorage.getItem(key);
    const next = key.replace(/^[^:]+:/, 'nova:');
    if (value !== null && localStorage.getItem(next) === null) {
      localStorage.setItem(next, value);
      localStorage.removeItem(key);
    }
  }
} catch {
  // Storage can be unavailable or full. Leave the existing data intact.
}
