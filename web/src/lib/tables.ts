/** "24, 25" style table list, "—" when empty. */
export const tableCodes = (tables: { code: string }[]) => (tables.length ? tables.map((t) => t.code).join(', ') : '—')
