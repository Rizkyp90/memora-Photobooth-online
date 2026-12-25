export const sessionName = (title: string, kind: string) => title || (kind === 'group' ? 'Group session' : 'Solo session');
export const styleName = (mode: string) => ({ strip: 'Photo strip', polaroid: 'Polaroid', custom: 'Free design' })[mode] ?? 'Design';
export const formatDate = (d: string) => new Intl.DateTimeFormat(undefined, { dateStyle: 'medium' }).format(new Date(d));
export const formatDateTime = (d: string) => new Intl.DateTimeFormat(undefined, { dateStyle: 'medium', timeStyle: 'short' }).format(new Date(d));
/** The calendar day in the visitor's time zone, as a date input writes it. */
export function localDay(d: string): string {
	const t = new Date(d);
	const two = (n: number) => String(n).padStart(2, '0');
	return `${t.getFullYear()}-${two(t.getMonth() + 1)}-${two(t.getDate())}`;
}
