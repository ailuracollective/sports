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

// react-doctor-disable-next-line react-doctor/no-high-complexity-react-function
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
      <Empty className="border-border bg-muted/30 rounded-[2px] border border-dashed p-10">
        <EmptyHeader>
          <EmptyTitle className="page-title text-2xl">
            {filtered ? "Sin resultados" : empty}
          </EmptyTitle>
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
                // react-doctor-disable-next-line react-doctor/no-array-index-as-key
                key={index}
                className={
                  column.className
                    ? `text-muted-foreground bg-muted/60 h-8 px-3 font-display text-[0.68rem] font-semibold tracking-[0.1em] uppercase ${column.className}`
                    : "text-muted-foreground bg-muted/60 h-8 px-3 font-display text-[0.68rem] font-semibold tracking-[0.1em] uppercase"
                }
                scope="col"
              >
                {column.header}
              </TableHead>
            ))}
          </TableRow>
        </TableHeader>
        <TableBody>
          {rows.map((row) => (
            <TableRow key={getKey(row)} className="group hover:bg-muted/40">
              {columns.map((column, index) => (
                <TableCell
                  // react-doctor-disable-next-line react-doctor/no-array-index-as-key
                  key={index}
                  className={
                    column.className
                      ? `h-[52px] px-3 text-[13px] group-hover:first:shadow-[inset_3px_0_0_var(--lane)] ${column.className}`
                      : "h-[52px] px-3 text-[13px] group-hover:first:shadow-[inset_3px_0_0_var(--lane)]"
                  }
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
