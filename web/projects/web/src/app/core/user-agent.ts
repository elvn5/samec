/** Short human label for a User-Agent string ("Chrome on Windows", "Erkek app · Pixel 7, Android 15"). */
export function describeUserAgent(ua: string): string {
  if (!ua) return 'Unknown device';
  const app = /erkek-mobile\/\S+\s*\(([^)]*)\)/.exec(ua);
  if (app) {
    const details = app[1]
      .split(';')
      .map((p) => p.trim())
      .filter(Boolean)
      .reverse()
      .join(', ');
    return details ? `Erkek app · ${details}` : 'Erkek app';
  }
  if (/erkek-mobile|ktor/i.test(ua)) return 'Erkek app';
  const browser = /Edg\//.test(ua)
    ? 'Edge'
    : /OPR\//.test(ua)
      ? 'Opera'
      : /Firefox\//.test(ua)
        ? 'Firefox'
        : /Chrome\//.test(ua)
          ? 'Chrome'
          : /Safari\//.test(ua)
            ? 'Safari'
            : '';
  const os = /Android/.test(ua)
    ? 'Android'
    : /iPhone|iPad|iOS/.test(ua)
      ? 'iOS'
      : /Windows/.test(ua)
        ? 'Windows'
        : /Mac OS X|Macintosh/.test(ua)
          ? 'macOS'
          : /Linux/.test(ua)
            ? 'Linux'
            : '';
  if (browser && os) return `${browser} on ${os}`;
  return browser || os || ua.slice(0, 60);
}
