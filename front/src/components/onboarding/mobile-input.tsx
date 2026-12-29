import { forwardRef, type InputHTMLAttributes } from "react";

import { cn } from "../../lib/utils";

/** A 10-digit Indian mobile number input with a fixed +91 prefix; non-digits are dropped as typed. */
export const MobileInput = forwardRef<HTMLInputElement, InputHTMLAttributes<HTMLInputElement>>(
  ({ className, onChange, ...props }, ref) => (
    <div
      className={cn(
        "flex h-11 items-center rounded-md border border-input bg-card shadow-xs transition-colors",
        "focus-within:ring-1 focus-within:ring-ring has-aria-invalid:border-destructive",
        className,
      )}
    >
      <span className="border-r border-input px-3 text-sm font-semibold text-muted-foreground">
        +91
      </span>
      <input
        ref={ref}
        type="tel"
        inputMode="numeric"
        autoComplete="tel-national"
        maxLength={10}
        placeholder="98765 43210"
        className="h-full min-w-0 flex-1 rounded-r-md bg-transparent px-3 text-base tracking-wide outline-hidden placeholder:text-muted-foreground/60 md:text-sm"
        onChange={(event) => {
          event.target.value = event.target.value.replace(/\D/g, "").slice(0, 10);
          onChange?.(event);
        }}
        {...props}
      />
    </div>
  ),
);
MobileInput.displayName = "MobileInput";
