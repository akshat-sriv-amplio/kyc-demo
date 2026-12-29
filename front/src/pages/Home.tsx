import { Link } from "react-router";
import { useEffect } from "react";
import { useNavigate } from "react-router";
import { ArrowRight, FileCheck2, Landmark, Smartphone } from "lucide-react";
import { Brand } from "../components/onboarding/brand";
import { Button } from "../components/ui/button";
import { getSession } from "../lib/session";

const STEPS = [
  {
    icon: Smartphone,
    title: "Verify your mobile",
    text: "Tell us your number and whether you invest as an individual or a non-individual. A one-time code confirms it.",
  },
  {
    icon: FileCheck2,
    title: "Add personal details",
    text: "Name, PAN, address, and clear copies of your PAN and Aadhaar cards.",
  },
  {
    icon: Landmark,
    title: "Link your bank",
    text: "Account number, IFSC and account type, so money moves to the right place.",
  },
];

export default function Home() {
  const navigate = useNavigate();

  useEffect(() => {
    if (getSession()) {
      void navigate("/fill-details", { replace: true });
    }
  }, [navigate]);

  return (
    <div className="relative min-h-screen overflow-hidden bg-primary-deep text-primary-foreground">
      <title>KYC Demo</title>
      <meta
        name="description"
        content="Sign up or log in to Arthaa. Verify your mobile number, add your personal and bank details, and open your investor account."
      />
      <meta property="og:title" content="Arthaa — Open your investor account" />
      <meta
        property="og:description"
        content="Sign up or log in to Arthaa. Verify your mobile number, add your personal and bank details, and open your investor account."
      />
      <meta property="og:type" content="website" />
      <meta name="twitter:card" content="summary" />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -right-40 -top-40 size-[34rem] rounded-full border border-primary-foreground/10"
      />
      <div
        aria-hidden="true"
        className="pointer-events-none absolute -right-16 -top-16 size-80 rounded-full border border-gold/30"
      />

      <div className="relative mx-auto flex min-h-screen max-w-6xl flex-col px-5 sm:px-8">
        <header className="grid grid-cols-[minmax(0,1fr)_auto] items-center gap-4 py-6">
          <Brand />
          <Link
            to="/login"
            className="rounded-md px-3 py-2 text-sm font-semibold text-primary-foreground/85 hover:text-primary-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-gold"
          >
            Log in
          </Link>
        </header>

        <main className="flex flex-1 flex-col justify-center py-12 lg:py-16">
          <p className="text-sm font-semibold tracking-[0.18em] text-gold uppercase">
            Investor onboarding
          </p>
          <h1 className="mt-5 max-w-3xl text-5xl leading-[1.05] font-normal sm:text-6xl lg:text-7xl">
            Your investor account, opened in <em className="text-gold">three short steps.</em>
          </h1>
          <p className="mt-6 max-w-xl text-lg text-primary-foreground/75">
            Keep your PAN, Aadhaar and bank details handy. It takes about five minutes, and you can
            start with just your mobile number.
          </p>

          <div className="mt-10 flex flex-col gap-3 sm:flex-row">
            <Button
              render={<Link to="/sign-up" />}
              size="lg"
              className="h-13 bg-gold px-8 text-base font-semibold text-gold-foreground hover:bg-gold/90"
            >
              Sign up <ArrowRight />
            </Button>
            <Button
              render={<Link to="/login" />}
              size="lg"
              variant="outline"
              className="h-13 border-primary-foreground/30 bg-transparent px-8 text-base font-semibold text-primary-foreground hover:bg-primary-foreground/10 hover:text-primary-foreground"
            >
              Log in
            </Button>
          </div>

          <ol className="mt-16 grid gap-px overflow-hidden rounded-2xl border border-primary-foreground/15 bg-primary-foreground/15 md:grid-cols-3">
            {STEPS.map((step, index) => (
              <li key={step.title} className="bg-primary-deep p-6">
                <div className="flex items-center justify-between">
                  <step.icon className="size-6 text-gold" aria-hidden="true" />
                  <span className="font-display text-sm text-primary-foreground/50">
                    0{index + 1}
                  </span>
                </div>
                <h2 className="mt-5 text-xl font-medium">{step.title}</h2>
                <p className="mt-2 text-sm leading-relaxed text-primary-foreground/70">
                  {step.text}
                </p>
              </li>
            ))}
          </ol>
        </main>
      </div>
    </div>
  );
}
