const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec'];

/** Timeline time: "now", "42s", "5m", "3h", "Dec 5", "Dec 5, 2025". */
export function relativeTime(iso: string, now = Date.now()): string {
  const t = new Date(iso);
  const s = Math.max(0, Math.floor((now - t.getTime()) / 1000));
  if (s < 5) return 'now';
  if (s < 60) return `${s}s`;
  if (s < 3600) return `${Math.floor(s / 60)}m`;
  if (s < 86400) return `${Math.floor(s / 3600)}h`;
  const day = `${MONTHS[t.getMonth()]} ${t.getDate()}`;
  return t.getFullYear() === new Date(now).getFullYear() ? day : `${day}, ${t.getFullYear()}`;
}

/** Post page time: "3:45 PM · Dec 5, 2026". */
export function fullTime(iso: string): string {
  const t = new Date(iso);
  const time = t.toLocaleTimeString('en-US', { hour: 'numeric', minute: '2-digit' });
  return `${time} · ${MONTHS[t.getMonth()]} ${t.getDate()}, ${t.getFullYear()}`;
}

/** "Joined December 2026". */
export function joined(iso: string): string {
  return new Date(iso).toLocaleDateString('en-US', { month: 'long', year: 'numeric' });
}

/** 999, 1.2K, 34K, 1.5M. */
export function compactNumber(n: number): string {
  if (n < 1000) return String(n);
  const [v, unit] = n < 1_000_000 ? [n / 1000, 'K'] : [n / 1_000_000, 'M'];
  return (v < 10 ? Math.floor(v * 10) / 10 : Math.floor(v)) + unit;
}

/** Day heading for history: "Today", "Yesterday", "Monday, December 1". */
export function dayLabel(iso: string, now = new Date()): string {
  const d = new Date(iso);
  const start = (x: Date) => new Date(x.getFullYear(), x.getMonth(), x.getDate()).getTime();
  const diff = Math.round((start(now) - start(d)) / 86_400_000);
  if (diff === 0) return 'Today';
  if (diff === 1) return 'Yesterday';
  const opts: Intl.DateTimeFormatOptions = { weekday: 'long', month: 'long', day: 'numeric' };
  if (d.getFullYear() !== now.getFullYear()) opts.year = 'numeric';
  return d.toLocaleDateString('en-US', opts);
}

export type Segment =
  | { kind: 'text'; text: string }
  | { kind: 'mention'; text: string; username: string }
  | { kind: 'tag'; text: string }
  | { kind: 'url'; text: string; href: string };

const TOKEN = /(https?:\/\/[^\s]+)|(^|[^\w@])@(\w{3,15})|(^|[^\w#])#([\p{L}\p{N}_]+)/gu;

/** Splits post text into plain text, @mentions, #hashtags and links, for safe rendering. */
export function segments(body: string): Segment[] {
  const out: Segment[] = [];
  let last = 0;
  const push = (text: string) => {
    if (text) out.push({ kind: 'text', text });
  };
  for (const m of body.matchAll(TOKEN)) {
    const at = m.index ?? 0;
    if (m[1]) {
      const href = m[1].replace(/[.,!?)]+$/, '');
      push(body.slice(last, at));
      out.push({ kind: 'url', text: href.replace(/^https?:\/\/(www\.)?/, ''), href });
      last = at + href.length;
    } else if (m[3]) {
      const start = at + m[2].length;
      push(body.slice(last, start));
      out.push({ kind: 'mention', text: '@' + m[3], username: m[3] });
      last = start + 1 + m[3].length;
    } else if (m[5]) {
      const start = at + m[4].length;
      push(body.slice(last, start));
      out.push({ kind: 'tag', text: '#' + m[5] });
      last = start + 1 + m[5].length;
    }
  }
  push(body.slice(last));
  return out;
}

const AVATAR_COLORS = ['#1d9bf0', '#7856ff', '#f91880', '#ff7a00', '#00ba7c', '#e0245e', '#17bf63', '#794bc4'];

/** Stable background colour for an avatar without a picture. */
export function avatarColor(seed: string): string {
  let h = 0;
  for (const ch of seed) h = (h * 31 + ch.charCodeAt(0)) >>> 0;
  return AVATAR_COLORS[h % AVATAR_COLORS.length];
}

export function displayName(u: { name: string; username: string }): string {
  return u.name.trim() || u.username;
}
