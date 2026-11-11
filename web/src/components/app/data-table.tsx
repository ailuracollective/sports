import { Button } from "@/components/shadcn/button";
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyTitle,
} from "@/components/shadcn/empty";
import { surfaceClass } from "@/components/app/page";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/shadcn/table";

export type Column<TRow> = {
  header: React.ReactNode;
  cell: (row: TRow) => React.ReactNode;
  className?: string;
};

export function DataTable<TRow>({
  columns,
  rows,
  getKey,
  empty,
  emptyHint,
  emptyAction,
  filtered = false,
  onClear,
}: {
  columns: Array<Column<TRow>>;
  rows: TRow[];
  getKey: (row: TRow) => string;
  empty: string;
  emptyHint?: string;
  emptyAction?: React.ReactNode;
  /** The rows are empty because a filter matched nothing, not because there is no data. */
  filtered?: boolean;
  onClear?: () => void;
}) {
  if (rows.length === 0) {
    return (
      <Empty className="border border-dashed p-10">
        <EmptyHeader>
          <EmptyTitle className="text-base">{filtered ? "Sin resultados" : empty}</EmptyTitle>
          {filtered ? (
            <EmptyDescription>Ningún registro coincide con los filtros.</EmptyDescription>
          ) : emptyHint ? (
            <EmptyDescription>{emptyHint}</EmptyDescription>
          ) : null}
        </EmptyHeader>
        {filtered ? (
          onClear ? (
            <EmptyContent>
              <Button variant="outline" size="sm" onClick={onClear}>
                Limpiar filtros
              </Button>
            </EmptyContent>
          ) : null
        ) : emptyAction ? (
          <EmptyContent>{emptyAction}</EmptyContent>
        ) : null}
      </Empty>
    );
  }

  return (
    <div className={surfaceClass}>
      <Table>
        <TableHeader>
          <TableRow className="hover:bg-transparent">
            {columns.map((column, index) => (
              <TableHead
                key={index}
                className={column.className ? `px-4 ${column.className}` : "px-4"}
                scope="col"
              >
                {column.header}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={getKey(row)}>
              {columns.map((column, index) => (
                <TableCell
                  key={index}
                  className={column.className ? `px-4 ${column.className}` : "px-4"}
                >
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
