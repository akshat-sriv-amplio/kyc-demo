import { Check } from "lucide-react";
import type { ReactNode } from "react";

// import { cn } from "@/lib/utils";
import { cn } from "../../lib/utils";

// import { Brand } from "./brand";
// import { Brand } from "./brand";
import { Brand } from "./brand";

const STEPS = [
  { title: "Verify your mobile", text: "A one-time code confirms it's really you." },
  { title: "Fill in your details", text: "Personal information, documents and bank account." },
  { title: "Continue to your account", text: "We take it from there." },
];

export function AuthShell({
  activeStep,
  headline,
  children,
}: {
  activeStep: number;
  headline: string;
  children: ReactNode;
}) {
  return (
    <div className="grid min-h-screen lg:grid-cols-[minmax(0,5fr)_minmax(0,7fr)]">
      <aside className="relative overflow-hidden bg-primary-deep px-6 py-5 text-primary-foreground lg:px-12 lg:py-10">
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -right-24 -top-24 size-80 rounded-full border border-primary-foreground/10"
        />
        <div
          aria-hidden="true"
          className="pointer-events-none absolute -right-10 -top-10 size-52 rounded-full border border-gold/30"
        />
        <div className="relative flex h-full flex-col">
          <Brand />
          <div className="hidden lg:mt-auto lg:block">
            <h2 className="max-w-sm text-4xl leading-tight font-normal">{headline}</h2>
            <ol className="mt-10 space-y-5">
              {STEPS.map((step, index) => {
                const done = index < activeStep;
                const active = index === activeStep;
                return (
                  <li
                    key={step.title}
                    aria-current={active ? "step" : undefined}
                    className="grid grid-cols-[auto_minmax(0,1fr)] gap-4"
                  >
                    <span
                      className={cn(
                        "flex size-8 items-center justify-center rounded-full border text-sm font-semibold",
                        done && "border-gold bg-gold text-gold-foreground",
                        active && "border-gold text-gold",
                        !done &&
                          !active &&
                          "border-primary-foreground/25 text-primary-foreground/50",
                      )}
                    >
                      {done ? <Check className="size-4" /> : index + 1}
                    </span>
                    <div className={cn(!done && !active && "opacity-55")}>
                      <p className="font-semibold">{step.title}</p>
                      <p className="text-sm text-primary-foreground/70">{step.text}</p>
                    </div>
                  </li>
                );
              })}
            </ol>
          </div>
        </div>
      </aside>
      <main className="flex items-start justify-center px-5 py-10 sm:px-8 lg:items-center lg:py-16">
        <div className="w-full max-w-md">{children}</div>
      </main>
    </div>
  );
}
