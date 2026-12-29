import { zodResolver } from "@hookform/resolvers/zod";
import { useNavigate } from "react-router";
import { ArrowRight, BadgeCheck, Landmark, LogOut, UserRound } from "lucide-react";
import { useEffect, useState, type ReactNode } from "react";
import { Controller, useForm } from "react-hook-form";
import { toast } from "sonner";

import { Brand } from "../components/onboarding/brand";
import { ChoiceCards } from "../components/onboarding/choice-cards";
import { describedBy, Field, inputClass } from "../components/onboarding/field";
import { FileField } from "../components/onboarding/file-field";
import { Button } from "../components/ui/button";
import { Input } from "../components/ui/input";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "../components/ui/select";
import { Skeleton } from "../components/ui/skeleton";
import {
  ACCOUNT_TYPES,
  detailsSchema,
  GENDERS,
  INDIAN_STATES,
  investorTypeLabel,
  maskMobile,
  type DetailsInput,
  type DetailsOutput,
} from "../lib/onboarding";

import { endSession, getSession, saveSubmission, type OnboardingSession } from "../lib/session";
import { cn } from "../lib/utils";

function Section({
  number,
  icon,
  title,
  description,
  children,
}: {
  number: string;
  icon: ReactNode;
  title: string;
  description: string;
  children: ReactNode;
}) {
  return (
    <section className="rounded-2xl border bg-card p-5 shadow-card sm:p-8">
      <div className="grid grid-cols-[auto_minmax(0,1fr)] items-start gap-4 border-b pb-5">
        <span className="flex size-11 items-center justify-center rounded-xl bg-accent text-primary">
          {icon}
        </span>
        <div>
          <p className="text-xs font-semibold tracking-[0.16em] text-muted-foreground uppercase">
            Step {number}
          </p>
          <h2 className="text-2xl font-medium">{title}</h2>
          <p className="mt-1 text-sm text-muted-foreground">{description}</p>
        </div>
      </div>
      <div className="mt-6 grid gap-x-5 gap-y-5 sm:grid-cols-2">{children}</div>
    </section>
  );
}

function FillDetails() {
  const navigate = useNavigate();
  const [session, setSession] = useState<OnboardingSession | null>(null);

  useEffect(() => {
    const current = getSession();
    if (!current) {
      void navigate("/sign-up", { replace: true });
      return;
    }
    setSession(current);
  }, [navigate]);

  const {
    register,
    control,
    handleSubmit,
    formState: { errors, isSubmitting },
  } = useForm<DetailsInput, unknown, DetailsOutput>({
    resolver: zodResolver(detailsSchema),
    mode: "onTouched",
    defaultValues: {
      name: "",
      pan: "",
      dateOfBirth: "",
      addressLine1: "",
      addressLine2: "",
      city: "",
      pinCode: "",
      accountNumber: "",
      ifsc: "",
      accountHolderName: "",
    },
  });

  function onSubmit(values: DetailsOutput) {
    saveSubmission({
      name: values.name,
      pan: values.pan,
      city: values.city,
      state: values.state,
      accountNumber: values.accountNumber,
      ifsc: values.ifsc,
      accountType: values.accountType,
      documents: [values.panFront.name, values.aadhaarFront.name, values.aadhaarBack.name],
    });
    void navigate("/success");
  }

  function logOut() {
    endSession();
    void navigate("/");
  }

  const digitsOnly = (max: number) => ({
    inputMode: "numeric" as const,
    maxLength: max,
    onInput: (event: React.FormEvent<HTMLInputElement>) => {
      event.currentTarget.value = event.currentTarget.value.replace(/\D/g, "").slice(0, max);
    },
  });

  const today = new Date().toISOString().slice(0, 10);

  return (
    <div className="min-h-screen">
      <title>Fill in your details — Arthaa</title>
      <meta
        name="description"
        content="Add your personal information, PAN and Aadhaar documents, and bank account to finish opening your Arthaa investor account."
      />
      <meta property="og:title" content="Fill in your details — Arthaa" />
      <meta
        property="og:description"
        content="Add your personal information, PAN and Aadhaar documents, and bank account to finish opening your Arthaa investor account."
      />
      <meta property="og:type" content="website" />
      <meta name="twitter:card" content="summary" />
      <meta name="robots" content="noindex" />
      <header className="bg-primary-deep text-primary-foreground">
        <div className="mx-auto grid max-w-3xl grid-cols-[minmax(0,1fr)_auto] items-center gap-4 px-5 py-4 sm:px-8">
          <Brand />
          <button
            type="button"
            onClick={logOut}
            className="inline-flex items-center gap-1.5 rounded-md px-2 py-1.5 text-sm font-semibold text-primary-foreground/80 hover:text-primary-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-gold"
          >
            <LogOut className="size-4" /> Log out
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-3xl px-5 py-10 sm:px-8">
        <div className="mb-8">
          {session ? (
            <p className="inline-flex items-center gap-1.5 rounded-full bg-accent px-3 py-1 text-sm font-semibold text-accent-foreground">
              <BadgeCheck className="size-4 text-success" aria-hidden="true" />
              {maskMobile(session.mobile)} verified · {investorTypeLabel(session.investorType)}
            </p>
          ) : (
            <Skeleton className="h-7 w-64 rounded-full" />
          )}
          <h1 className="mt-4 text-4xl font-medium sm:text-5xl">Tell us about you</h1>
          <p className="mt-3 max-w-xl text-muted-foreground">
            Fill in both sections below. Enter details exactly as they appear on your PAN card and
            bank records.
          </p>
        </div>

        <form
          onSubmit={handleSubmit(onSubmit, () => toast.error("Please fix the highlighted fields."))}
          noValidate
          className="space-y-6"
        >
          <fieldset disabled={!session} className="space-y-6">
            <Section
              number="1 of 2"
              icon={<UserRound className="size-5" />}
              title="Personal details"
              description="Your identity, address and KYC documents."
            >
              <Field id="name" label="Name" error={errors.name?.message}>
                <Input
                  id="name"
                  autoComplete="name"
                  placeholder="As on PAN card"
                  className={inputClass}
                  {...describedBy("name", errors.name?.message)}
                  {...register("name")}
                />
              </Field>

              <Field id="pan" label="PAN" error={errors.pan?.message}>
                <Input
                  id="pan"
                  placeholder="ABCDE1234F"
                  maxLength={10}
                  autoCapitalize="characters"
                  className={cn(inputClass, "uppercase placeholder:normal-case")}
                  {...describedBy("pan", errors.pan?.message)}
                  {...register("pan")}
                />
              </Field>

              <Field id="dateOfBirth" label="Date of birth" error={errors.dateOfBirth?.message}>
                <Input
                  id="dateOfBirth"
                  type="date"
                  max={today}
                  min="1900-01-01"
                  autoComplete="bday"
                  className={inputClass}
                  {...describedBy("dateOfBirth", errors.dateOfBirth?.message)}
                  {...register("dateOfBirth")}
                />
              </Field>

              <ChoiceCards
                id="gender"
                legend="Gender"
                choices={GENDERS}
                registration={register("gender")}
                error={errors.gender?.message}
              />

              <Field
                id="addressLine1"
                label="Address line 1"
                error={errors.addressLine1?.message}
                className="sm:col-span-2"
              >
                <Input
                  id="addressLine1"
                  autoComplete="address-line1"
                  placeholder="Flat / house number, building"
                  className={inputClass}
                  {...describedBy("addressLine1", errors.addressLine1?.message)}
                  {...register("addressLine1")}
                />
              </Field>

              <Field
                id="addressLine2"
                label="Address line 2"
                optional
                error={errors.addressLine2?.message}
                className="sm:col-span-2"
              >
                <Input
                  id="addressLine2"
                  autoComplete="address-line2"
                  placeholder="Street, area, landmark"
                  className={inputClass}
                  {...describedBy("addressLine2", errors.addressLine2?.message)}
                  {...register("addressLine2")}
                />
              </Field>

              <Field id="city" label="City" error={errors.city?.message}>
                <Input
                  id="city"
                  autoComplete="address-level2"
                  className={inputClass}
                  {...describedBy("city", errors.city?.message)}
                  {...register("city")}
                />
              </Field>

              <Field id="state" label="State" error={errors.state?.message}>
                <Controller
                  control={control}
                  name="state"
                  render={({ field }) => (
                    <Select
                      {...(field.value ? { value: field.value } : {})}
                      onValueChange={field.onChange}
                    >
                      <SelectTrigger
                        id="state"
                        ref={field.ref}
                        onBlur={field.onBlur}
                        className={cn(inputClass, "w-full")}
                        {...describedBy("state", errors.state?.message)}
                      >
                        <SelectValue placeholder="Select a state" />
                      </SelectTrigger>
                      <SelectContent className="max-h-72">
                        {INDIAN_STATES.map((state) => (
                          <SelectItem key={state} value={state}>
                            {state}
                          </SelectItem>
                        ))}
                      </SelectContent>
                    </Select>
                  )}
                />
              </Field>

              <Field id="pinCode" label="Pin code" error={errors.pinCode?.message}>
                <Input
                  id="pinCode"
                  autoComplete="postal-code"
                  placeholder="6 digits"
                  className={inputClass}
                  {...digitsOnly(6)}
                  {...describedBy("pinCode", errors.pinCode?.message)}
                  {...register("pinCode")}
                />
              </Field>

              <div className="grid gap-5 border-t pt-6 sm:col-span-2 sm:grid-cols-3">
                <Controller
                  control={control}
                  name="panFront"
                  render={({ field, fieldState }) => (
                    <FileField
                      id="panFront"
                      label="PAN card front side"
                      value={field.value}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      error={fieldState.error?.message}
                    />
                  )}
                />
                <Controller
                  control={control}
                  name="aadhaarFront"
                  render={({ field, fieldState }) => (
                    <FileField
                      id="aadhaarFront"
                      label="Aadhaar card front side"
                      value={field.value}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      error={fieldState.error?.message}
                    />
                  )}
                />
                <Controller
                  control={control}
                  name="aadhaarBack"
                  render={({ field, fieldState }) => (
                    <FileField
                      id="aadhaarBack"
                      label="Aadhaar card back side"
                      value={field.value}
                      onChange={field.onChange}
                      onBlur={field.onBlur}
                      error={fieldState.error?.message}
                    />
                  )}
                />
              </div>
            </Section>

            <Section
              number="2 of 2"
              icon={<Landmark className="size-5" />}
              title="Bank details"
              description="The account your investments and payouts will use."
            >
              <Field
                id="accountNumber"
                label="Account number"
                error={errors.accountNumber?.message}
              >
                <Input
                  id="accountNumber"
                  autoComplete="off"
                  placeholder="9 to 18 digits"
                  className={inputClass}
                  {...digitsOnly(18)}
                  {...describedBy("accountNumber", errors.accountNumber?.message)}
                  {...register("accountNumber")}
                />
              </Field>

              <Field id="ifsc" label="IFSC code" error={errors.ifsc?.message}>
                <Input
                  id="ifsc"
                  placeholder="HDFC0001234"
                  maxLength={11}
                  autoCapitalize="characters"
                  className={cn(inputClass, "uppercase placeholder:normal-case")}
                  {...describedBy("ifsc", errors.ifsc?.message)}
                  {...register("ifsc")}
                />
              </Field>

              <Field
                id="accountHolderName"
                label="Account holder name"
                error={errors.accountHolderName?.message}
              >
                <Input
                  id="accountHolderName"
                  autoComplete="off"
                  placeholder="As per bank records"
                  className={inputClass}
                  {...describedBy("accountHolderName", errors.accountHolderName?.message)}
                  {...register("accountHolderName")}
                />
              </Field>

              <ChoiceCards
                id="accountType"
                legend="Account type"
                choices={ACCOUNT_TYPES}
                registration={register("accountType")}
                error={errors.accountType?.message}
              />
            </Section>
          </fieldset>

          <div className="flex flex-col-reverse items-stretch gap-3 pt-2 sm:flex-row sm:items-center sm:justify-between">
            <p className="text-sm text-muted-foreground">
              Check both sections before you continue.
            </p>
            <Button
              type="submit"
              size="lg"
              disabled={!session || isSubmitting}
              className="h-12 px-10 text-base"
            >
              Continue <ArrowRight />
            </Button>
          </div>
        </form>
      </main>
    </div>
  );
}

export default FillDetails;
