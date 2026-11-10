import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/shadcn/table";

export type Column<TRow> = {
  header: string;
  cell: (row: TRow) => React.ReactNode;
  className?: string;
};

export function DataTable<TRow>({
  columns,
  rows,
  getKey,
  empty,
}: {
  columns: Array<Column<TRow>>;
  rows: TRow[];
  getKey: (row: TRow) => string;
  empty: string;
}) {
  if (rows.length === 0) {
    return <p className="text-muted-foreground py-6 text-sm">{empty}</p>;
  }

  return (
    <div className="overflow-hidden rounded-2xl border">
      <Table>
        <TableHeader>
          <TableRow>
            {columns.map((column) => (
              <TableHead key={column.header} className={column.className}>
                {column.header}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={getKey(row)}>
              {columns.map((column) => (
                <TableCell key={column.header} className={column.className}>
                  {column.cell(row)}
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </div>
  );
}
