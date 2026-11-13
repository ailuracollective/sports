import { HugeiconsIcon } from "@hugeicons/react";
import { Image01Icon, Upload01Icon } from "@hugeicons/core-free-icons";
import { useEffect, useState } from "react";
import { useMutation } from "@tanstack/react-query";
import { z } from "zod";

import { FormMessage } from "@/components/app/form-message";
import { FormSheet } from "@/components/app/form-sheet";
import { ErrorNotice } from "@/components/app/page";
import { uploadToSignedURL, type MediaUploadAttributes } from "@/lib/api/media";
import { normalizeImage, type NormalizeAspect, type NormalizeFit } from "@/lib/image";
import { notifySuccess } from "@/lib/notify";
import type { Document } from "@/lib/api/jsonapi";

const MAX_BYTES = 10 * 1024 * 1024;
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
    "La imagen debe pesar menos de 10 MB.",
  );

export function MediaUploadSheet({
  open,
  onOpenChange,
  title,
  description,
  submitLabel,
  currentUrl,
  fit = "cover",
  aspect = "square",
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
  fit?: NormalizeFit;
  aspect?: NormalizeAspect;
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
      const normalized = await normalizeImage(next, { fit, aspect });
      const document = await onRequestUpload(normalized);
      await uploadToSignedURL(document.data.attributes, normalized);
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
        <div
          className="border-border bg-muted/30 grid place-items-center overflow-hidden border"
          style={{ width: 208, height: aspect === "portrait" ? 277 : 208 }}
        >
          {shown ? (
            <img
              src={shown}
              alt=""
              className={`size-full ${fit === "contain" ? "object-contain" : "object-cover"}`}
            />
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
        {fit === "contain"
          ? "La imagen se ajusta a 512×512 con fondo transparente antes de subir."
          : aspect === "portrait"
            ? "La imagen se recorta al centro y se convierte a WebP 384×512 antes de subir."
            : "La imagen se recorta al centro y se convierte a WebP 512×512 antes de subir."}{" "}
        Formatos JPEG, PNG o WebP; máximo 10 MB. El archivo va directo al almacenamiento privado con
        una URL firmada, nunca a través de la API.
      </FormMessage>

      {localError ? <ErrorNotice error={new Error(localError)} /> : null}
      {!file && !currentUrl ? (
        <p className="text-muted-foreground text-[11px]">Selecciona una imagen para continuar.</p>
      ) : null}
    </FormSheet>
  );
}
