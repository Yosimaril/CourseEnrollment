export function formatDate(date: Date | string): string {
    const parsed = date instanceof Date ? date : new Date(date);
    return new Intl.DateTimeFormat("en-GB", {
        weekday: "long",
        day: "numeric",
        month: "long",
        year: "numeric",
    }).format(parsed);
}
