import { HugeiconsIcon } from "@hugeicons/react";
import { Image01Icon, Upload01Icon } from "@hugeicons/core-free-icons";
import { useEffect, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { z } from "zod";

import { FormMessage } from "@/components/app/form-message";
import { FormSheet } from "@/components/app/form-sheet";
import { ErrorNotice } from "@/components/app/page";
import { uploadToSignedURL, type MediaUploadAttributes } from "@/lib/api/media";
import { notifySuccess } from "@/lib/notify";
import type { Document } from "@/lib/api/jsonapi";

const MAX_BYTES = 2 * 1024 * 1024;
const ALLOWED_TYPES = ["image/jpeg", "image/png", "image/webp"];

const fileSchema = z
  .custom<File>(
    (value) => typeof File !== "undefined" && value instanceof File,
    "Selecciona una imagen.",
  )
  .refine(
    (file) => Boolean(file) && ALLOWED_TYPES.includes(file.type),
    "Usa una imagen JPEG, PNG o WebP.",
  )
  .refine(
    (file) => Boolean(file) && file.size > 0 && file.size <= MAX_BYTES,
    "La imagen debe pesar menos de 2 MB.",
  );

export function MediaUploadSheet({
  open,
  onOpenChange,
  title,
  description,
  submitLabel,
  currentUrl,
  onRequestUpload,
  onConfirm,
  onUploaded,
}: {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  title: string;
  description?: string;
  submitLabel: string;
  currentUrl?: string;
  onRequestUpload: (file: File) => Promise<Document<MediaUploadAttributes>>;
  onConfirm: () => Promise<void>;
  onUploaded: () => void;
}) {
  const [file, setFile] = useState<File | null>(null);
  const [localError, setLocalError] = useState<string>();
  const [preview, setPreview] = useState<string>();

  useEffect(() => {
    if (!open) return;
    setFile(null);
    setLocalError(undefined);
  }, [open]);

  useEffect(() => {
    if (!file) {
      setPreview(undefined);
      return;
    }
    const url = URL.createObjectURL(file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);

  const upload = useMutation({
    mutationFn: async (next: File) => {
      const document = await onRequestUpload(next);
      await uploadToSignedURL(document.data.attributes, next);
      await onConfirm();
    },
    onSuccess: () => {
      notifySuccess("Imagen actualizada", "La nueva imagen ya se ve en el registro.");
      onUploaded();
      onOpenChange(false);
    },
  });

  const shown = preview ?? currentUrl;

  return (
    <FormSheet
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      description={description}
      submitLabel={submitLabel}
      isPending={upload.isPending}
      error={upload.error}
      onSubmit={(event) => {
        event.preventDefault();
        const parsed = fileSchema.safeParse(file);
        if (!parsed.success) {
          setLocalError(parsed.error.issues[0]?.message);
          return;
        }
        setLocalError(undefined);
        upload.mutate(parsed.data);
      }}
    >
      <div className="grid justify-items-center gap-3">
        <div className="border-border bg-muted/30 grid size-52 place-items-center overflow-hidden border">
          {shown ? (
            <img src={shown} alt="" className="size-full object-cover" />
          ) : (
            <HugeiconsIcon
              icon={Image01Icon}
              strokeWidth={1.5}
              className="text-muted-foreground size-10"
            />
          )}
        </div>
        <label className="border-border hover:bg-muted/40 inline-flex cursor-pointer items-center gap-2 border px-3 py-2 text-xs font-semibold">
          <HugeiconsIcon icon={Upload01Icon} strokeWidth={2} className="size-4" />
          Seleccionar imagen
          <input
            type="file"
            accept="image/jpeg,image/png,image/webp"
            className="sr-only"
            onChange={(event) => {
              setLocalError(undefined);
              setFile(event.target.files?.[0] ?? null);
            }}
          />
        </label>
        {file ? (
          <p className="text-muted-foreground max-w-full truncate text-[11px]">{file.name}</p>
        ) : null}
      </div>

      <FormMessage>
        La imagen se sube directamente al almacenamiento privado con una URL firmada. El servidor no
        recibe ni reenvía el archivo. Formatos JPEG, PNG o WebP; máximo 2 MB.
      </FormMessage>

      {localError ? <ErrorNotice error={new Error(localError)} /> : null}
      {!file && !currentUrl ? (
        <p className="text-muted-foreground text-[11px]">Selecciona una imagen para continuar.</p>
      ) : null}
    </FormSheet>
  );
}
