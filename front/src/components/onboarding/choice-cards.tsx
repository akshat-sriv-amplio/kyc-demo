import type { LucideIcon } from "lucide-react";
import type { UseFormRegisterReturn } from "react-hook-form";

// import { cn } from "@/lib/utils";
import { cn } from "../../lib/utils";

import { FieldError } from "./field";

export interface Choice {
  value: string;
  label: string;
  description?: string;
  icon?: LucideIcon;
}

/** A radio group shown as selectable cards; `registration` comes from react-hook-form's register(). */
export function ChoiceCards({
  id,
  legend,
  choices,
  registration,
  error,
  className,
}: {
  id: string;
  legend: string;
  choices: readonly Choice[];
  registration: UseFormRegisterReturn;
  error?: string | undefined;
  className?: string;
}) {
  return (
    <fieldset
      className={cn("space-y-1.5", className)}
      aria-describedby={error ? `${id}-error` : undefined}
    >
      <legend className="mb-1.5 text-sm leading-none font-medium">{legend}</legend>
      <div
        className="grid gap-2.5"
        style={{ gridTemplateColumns: `repeat(${choices.length}, minmax(0, 1fr))` }}
      >
        {choices.map((choice) => {
          const Icon = choice.icon;
          return (
            <label
              key={choice.value}
              className={cn(
                "flex cursor-pointer items-center gap-3 rounded-lg border border-input bg-card px-3.5 py-3 text-sm transition-colors",
                "hover:border-primary/50 has-checked:border-primary has-checked:bg-accent has-checked:text-accent-foreground",
                "has-focus-visible:ring-2 has-focus-visible:ring-ring",
                error && "border-destructive",
              )}
            >
              <input type="radio" value={choice.value} className="peer sr-only" {...registration} />
              {Icon ? <Icon className="size-5 shrink-0 text-primary" aria-hidden="true" /> : null}
              <span className="min-w-0">
                <span className="block font-semibold">{choice.label}</span>
                {choice.description ? (
                  <span className="block text-xs text-muted-foreground">{choice.description}</span>
                ) : null}
              </span>
            </label>
          );
        })}
      </div>
      <FieldError id={`${id}-error`} message={error} />
    </fieldset>
  );
}
