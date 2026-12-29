import { useNavigate } from "react-router";
import { CheckCircle2 } from "lucide-react";
import { useEffect, useState } from "react";

import { Brand } from "../components/onboarding/brand";
import { Button } from "../components/ui/button";
import { Skeleton } from "../components/ui/skeleton";
import { ACCOUNT_TYPES, maskAccountNumber } from "../lib/onboarding";
import { endSession, getSession, getSubmission, type Submission } from "../lib/session";

function Success() {
  const navigate = useNavigate();
  const [submission, setSubmission] = useState<Submission | null>(null);

  useEffect(() => {
    const saved = getSubmission();
    if (!saved) {
      void navigate(getSession() ? "/fill-details" : "/sign-up", { replace: true });
      
      return;
    }
    setSubmission(saved);
  }, [navigate]);

  const rows = submission
    ? [
        ["Name", submission.name],
        ["PAN", submission.pan],
        ["Location", `${submission.city}, ${submission.state}`],
        ["Bank account", `${maskAccountNumber(submission.accountNumber)} · ${submission.ifsc}`],
        [
          "Account type",
          ACCOUNT_TYPES.find((type) => type.value === submission.accountType)?.label ??
            submission.accountType,
        ],
        ["Documents", `${submission.documents.length} uploaded`],
      ]
    : [];

  return (
    <div className="min-h-screen">
      <title>Details received — Arthaa</title>
      <meta name="description" content="Your Arthaa investor details have been received." />
      <meta property="og:title" content="Details received — Arthaa" />
      <meta property="og:description" content="Your Arthaa investor details have been received." />
      <meta property="og:type" content="website" />
      <meta name="twitter:card" content="summary" />
      <meta name="robots" content="noindex" />
      <header className="bg-primary-deep text-primary-foreground">
        <div className="mx-auto max-w-3xl px-5 py-4 sm:px-8">
          <Brand />
        </div>
      </header>
      <main className="mx-auto max-w-xl px-5 py-14 sm:px-8">
        <CheckCircle2 className="size-12 text-success" aria-hidden="true" />
        <h1 className="mt-5 text-4xl font-medium sm:text-5xl">Details received</h1>
        <p className="mt-3 text-muted-foreground">
          Thank you. Here's a summary of what you shared with us.
        </p>

        <dl className="mt-8 divide-y rounded-2xl border bg-card px-5 shadow-card sm:px-6">
          {submission
            ? rows.map(([label, value]) => (
                <div
                  key={label}
                  className="grid grid-cols-[8rem_minmax(0,1fr)] gap-4 py-3.5 text-sm"
                >
                  <dt className="text-muted-foreground">{label}</dt>
                  <dd className="font-semibold break-words">{value}</dd>
                </div>
              ))
            : Array.from({ length: 6 }, (_, index) => (
                <div key={index} className="py-3.5">
                  <Skeleton className="h-5 w-full" />
                </div>
              ))}
        </dl>

        <Button
          variant="outline"
          size="lg"
          className="mt-8 h-12"
          onClick={() => {
            endSession();
            void navigate("/");
          }}
        >
          Back to home
        </Button>
      </main>
    </div>
  );
}

export default Success;
