import { FileText, ImageIcon, UploadCloud, X } from "lucide-react";
import { useRef, useState, type DragEvent } from "react";

// import { DOCUMENT_ACCEPT, formatFileSize } from "@/lib/onboarding";
import { DOCUMENT_ACCEPT, formatFileSize } from "../../lib/onboarding";
import { cn } from "../../lib/utils";

import { FieldError } from "./field";

/** A single-document picker (click or drag and drop) controlled by the parent form. */
export function FileField({
  id,
  label,
  value,
  onChange,
  onBlur,
  error,
}: {
  id: string;
  label: string;
  value: File | undefined;
  onChange: (file: File | undefined) => void;
  onBlur: () => void;
  error?: string | undefined;
}) {
  const inputRef = useRef<HTMLInputElement>(null);
  const [dragging, setDragging] = useState(false);

  function pick(file: File | undefined) {
    onChange(file);
    onBlur();
  }

  function handleDrop(event: DragEvent<HTMLLabelElement>) {
    event.preventDefault();
    setDragging(false);
    pick(event.dataTransfer.files[0]);
  }

  const isImage = value?.type.startsWith("image/") ?? false;
  const FileIcon = isImage ? ImageIcon : FileText;

  return (
    <div className="space-y-1.5">
      <p className="text-sm leading-none font-medium" id={`${id}-label`}>
        {label}
      </p>
      <input
        ref={inputRef}
        id={id}
        type="file"
        accept={DOCUMENT_ACCEPT}
        className="peer sr-only"
        aria-labelledby={`${id}-label`}
        aria-invalid={error ? true : undefined}
        aria-describedby={error ? `${id}-error` : undefined}
        onChange={(event) => {
          pick(event.target.files?.[0]);
          event.target.value = "";
        }}
      />
      {value ? (
        <div
          className={cn(
            "grid min-h-24 grid-cols-[auto_minmax(0,1fr)_auto] items-center gap-3 rounded-lg border bg-accent/50 px-3.5 py-3",
            error ? "border-destructive" : "border-primary/40",
          )}
        >
          <span className="flex size-10 items-center justify-center rounded-md bg-card text-primary">
            <FileIcon className="size-5" aria-hidden="true" />
          </span>
          <div className="min-w-0">
            <p className="truncate text-sm font-semibold">{value.name}</p>
            <p className="text-xs text-muted-foreground">{formatFileSize(value.size)}</p>
            <button
              type="button"
              onClick={() => inputRef.current?.click()}
              className="mt-0.5 rounded-sm text-xs font-semibold text-primary underline-offset-4 hover:underline focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring"
            >
              Replace
            </button>
          </div>
          <button
            type="button"
            onClick={() => pick(undefined)}
            aria-label={`Remove ${label}`}
            className="flex size-8 items-center justify-center rounded-md text-muted-foreground hover:bg-card hover:text-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring"
          >
            <X className="size-4" />
          </button>
        </div>
      ) : (
        <label
          htmlFor={id}
          onDragOver={(event) => {
            event.preventDefault();
            setDragging(true);
          }}
          onDragLeave={() => setDragging(false)}
          onDrop={handleDrop}
          className={cn(
            "flex min-h-24 cursor-pointer flex-col items-center justify-center gap-1 rounded-lg border border-dashed bg-card px-3 py-4 text-center transition-colors",
            "hover:border-primary/60 hover:bg-accent/40 peer-focus-visible:ring-2 peer-focus-visible:ring-ring",
            dragging && "border-primary bg-accent/60",
            error ? "border-destructive" : "border-input",
          )}
        >
          <UploadCloud className="size-5 text-primary" aria-hidden="true" />
          <span className="text-sm font-semibold">Choose a file or drop it here</span>
          <span className="text-xs text-muted-foreground">PDF, JPG, JPEG or PNG · up to 5 MB</span>
        </label>
      )}
      <FieldError id={`${id}-error`} message={error} />
    </div>
  );
}
