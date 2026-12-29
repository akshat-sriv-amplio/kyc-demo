// import { Link } from "@tanstack/react-router";
import { Link } from "react-router";

import { cn } from "../../lib/utils";
import { getSession } from "../../lib/session";

export function BrandMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 32 32" aria-hidden="true" className={cn("size-8", className)}>
      <rect width="32" height="32" rx="8" className="fill-primary-foreground/10" />
      <path
        d="M8 23 16 8l8 15"
        fill="none"
        strokeWidth="2.6"
        strokeLinecap="round"
        strokeLinejoin="round"
        className="stroke-current"
      />
      <path d="M11.5 18.5h9" strokeWidth="2.6" strokeLinecap="round" className="stroke-gold" />
    </svg>
  );
}

export function Brand({ className }: { className?: string }) {
  const destination = getSession() ? "/fill-details" : "/";

  return (
    <Link
      to={destination}
      aria-label="Arthaa home"
      className={cn(
        "inline-flex items-center gap-2.5 rounded-md focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring",
        className,
      )}
    >
      <BrandMark />
      <span className="font-display text-xl font-medium tracking-tight">KYC Demo</span>
    </Link>
  );
}
