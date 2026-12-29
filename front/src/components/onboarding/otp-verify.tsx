// import { ArrowLeft, ShieldCheck } from "lucide-react";
// import { useEffect, useState, type FormEvent } from "react";

// import { Button } from "../ui/button";
// import { InputOTP, InputOTPGroup, InputOTPSlot } from "../ui/input-otp";

// import { generateOtp, maskMobile, OTP_LENGTH, OTP_RESEND_SECONDS } from "../../lib/onboarding";


// import { FieldError } from "./field";
// const MAX_ATTEMPTS = 5;

// /**
//  * Sends a one-time code for `mobile` and calls onVerified once the right code is entered.
//  * There is no SMS service behind this screen yet: the code is created in the browser and shown
//  * in the demo notice. Replace `sendCode` and the comparison in `submit` when a provider is wired.
//  */
// export function OtpVerify({
//   mobile,
//   onVerified,
//   onChangeNumber,
// }: {
//   mobile: string;
//   onVerified: () => void;
//   onChangeNumber: () => void;
// }) {
//   const [sentCode, setSentCode] = useState<string | null>(null);
//   const [code, setCode] = useState("");
//   const [error, setError] = useState<string | undefined>();
//   const [attempts, setAttempts] = useState(0);
//   const [secondsLeft, setSecondsLeft] = useState(OTP_RESEND_SECONDS);

//   function sendCode() {
//     setSentCode(generateOtp());
//     setCode("");
//     setError(undefined);
//     setAttempts(0);
//     setSecondsLeft(OTP_RESEND_SECONDS);
//   }

//   useEffect(() => {
//     sendCode();
//   }, [mobile]);

//   useEffect(() => {
//     if (secondsLeft <= 0) return;
//     const timer = window.setTimeout(() => setSecondsLeft((value) => value - 1), 1000);
//     return () => window.clearTimeout(timer);
//   }, [secondsLeft]);

//   const locked = attempts >= MAX_ATTEMPTS;

//   function submit(event: FormEvent) {
//     event.preventDefault();
//     if (locked || code.length !== OTP_LENGTH) return;
//     if (code === sentCode) {
//       onVerified();
//       return;
//     }
//     const used = attempts + 1;
//     setAttempts(used);
//     setCode("");
//     setError(
//       used >= MAX_ATTEMPTS
//         ? "Too many incorrect attempts. Request a new code to continue."
//         : `That code doesn't match. ${MAX_ATTEMPTS - used} ${MAX_ATTEMPTS - used === 1 ? "attempt" : "attempts"} left.`,
//     );
//   }

//   return (
//     <form onSubmit={submit} noValidate className="space-y-6">
//       <div>
//         <button
//           type="button"
//           onClick={onChangeNumber}
//           className="mb-6 inline-flex items-center gap-1.5 rounded-sm text-sm font-medium text-muted-foreground hover:text-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring"
//         >
//           <ArrowLeft className="size-4" /> Change number
//         </button>
//         <h1 className="text-3xl font-medium">Enter the code</h1>
//         <p className="mt-2 text-muted-foreground">
//           We sent a {OTP_LENGTH}-digit code to{" "}
//           <span className="font-semibold text-foreground">{maskMobile(mobile)}</span>.
//         </p>
//       </div>

//       {sentCode ? (
//         <div
//           data-testid="demo-otp"
//           className="rounded-lg border border-dashed border-gold bg-gold/15 px-4 py-3 text-sm text-gold-foreground"
//         >
//           <p className="font-semibold">Demo mode — no SMS is sent</p>
//           <p>
//             Your code is{" "}
//             <span
//               data-testid="demo-otp-code"
//               className="font-mono text-base font-bold tracking-widest"
//             >
//               {sentCode}
//             </span>
//           </p>
//         </div>
//       ) : null}

//       <div className="space-y-2">
//         <InputOTP
//           maxLength={OTP_LENGTH}
//           value={code}
//           onChange={(value) => {
//             setCode(value.replace(/\D/g, ""));
//             if (!locked) setError(undefined);
//           }}
//           disabled={locked}
//           inputMode="numeric"
//           autoComplete="one-time-code"
//           autoFocus
//           aria-label="One-time code"
//           aria-invalid={error ? true : undefined}
//           aria-describedby={error ? "otp-error" : undefined}
//           containerClassName="justify-between"
//         >
//           <InputOTPGroup className="w-full justify-between gap-2">
//             {Array.from({ length: OTP_LENGTH }, (_, index) => (
//               <InputOTPSlot
//                 key={index}
//                 index={index}
//                 className="h-13 w-full max-w-13 rounded-md border border-input bg-card text-xl font-semibold first:rounded-l-md last:rounded-r-md"
//               />
//             ))}
//           </InputOTPGroup>
//         </InputOTP>
//         <FieldError id="otp-error" message={error} />
//       </div>

//       <Button
//         type="submit"
//         size="lg"
//         className="h-12 w-full text-base"
//         disabled={locked || code.length !== OTP_LENGTH}
//       >
//         <ShieldCheck /> Verify and continue
//       </Button>

//       <p className="text-center text-sm text-muted-foreground" aria-live="polite">
//         {secondsLeft > 0 ? (
//           <>Resend code in {secondsLeft}s</>
//         ) : (
//           <>
//             Didn't get it?{" "}
//             <button
//               type="button"
//               onClick={sendCode}
//               className="rounded-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring"
//             >
//               Resend code
//             </button>
//           </>
//         )}
//       </p>
//     </form>
//   );
// }


import { ArrowLeft, ShieldCheck } from "lucide-react";
import { useEffect, useState, type FormEvent } from "react";

import { Button } from "../ui/button";
import { InputOTP, InputOTPGroup, InputOTPSlot } from "../ui/input-otp";

import { maskMobile, OTP_LENGTH } from "../../lib/onboarding";

import { FieldError } from "./field";

type OtpVerifyProps = {
  mobile: string;
  initialOtp?: string;
  resendAfterSeconds: number;

  onVerify: (otp: string) => Promise<void>;

  onResend: () => Promise<{
    otp?: string;
    resendAfterSeconds: number;
  }>;

  onChangeNumber: () => void;
};

export function OtpVerify({
  mobile,
  initialOtp,
  resendAfterSeconds,
  onVerify,
  onResend,
  onChangeNumber,
}: OtpVerifyProps) {
  const [sentCode, setSentCode] = useState<string | null>(initialOtp ?? null);
  const [code, setCode] = useState("");
  const [error, setError] = useState<string | undefined>();
  const [secondsLeft, setSecondsLeft] = useState(resendAfterSeconds);

  const [isVerifying, setIsVerifying] = useState(false);
  const [isResending, setIsResending] = useState(false);

  // Keep the displayed OTP synchronized with the initial server response.
  useEffect(() => {
    setSentCode(initialOtp ?? null);
  }, [initialOtp]);

  // Start the countdown using the cooldown returned by the backend.
  useEffect(() => {
    setSecondsLeft(resendAfterSeconds);
  }, [resendAfterSeconds]);

  // Countdown timer.
  useEffect(() => {
    if (secondsLeft <= 0) return;

    const timer = window.setTimeout(() => {
      setSecondsLeft((value) => Math.max(0, value - 1));
    }, 1000);

    return () => window.clearTimeout(timer);
  }, [secondsLeft]);

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();

    if (code.length !== OTP_LENGTH || isVerifying || isResending) {
      return;
    }

    setError(undefined);
    setIsVerifying(true);

    try {
      await onVerify(code);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "OTP verification failed. Please try again.",
      );

      setCode("");
    } finally {
      setIsVerifying(false);
    }
  }

  async function resendCode() {
    if (secondsLeft > 0 || isResending || isVerifying) {
      return;
    }

    setError(undefined);
    setIsResending(true);

    try {
      const response = await onResend();

      setSentCode(response.otp ?? null);
      setCode("");
      setSecondsLeft(response.resendAfterSeconds);
    } catch (err) {
      setError(
        err instanceof Error
          ? err.message
          : "Unable to resend OTP. Please try again.",
      );
    } finally {
      setIsResending(false);
    }
  }

  return (
    <form onSubmit={submit} noValidate className="space-y-6">
      <div>
        <button
          type="button"
          onClick={onChangeNumber}
          disabled={isVerifying || isResending}
          className="mb-6 inline-flex items-center gap-1.5 rounded-sm text-sm font-medium text-muted-foreground hover:text-foreground focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
        >
          <ArrowLeft className="size-4" /> Change number
        </button>

        <h1 className="text-3xl font-medium">Enter the code</h1>

        <p className="mt-2 text-muted-foreground">
          We sent a {OTP_LENGTH}-digit code to{" "}
          <span className="font-semibold text-foreground">
            {maskMobile(mobile)}
          </span>.
        </p>
      </div>

      {sentCode ? (
        <div
          data-testid="demo-otp"
          className="rounded-lg border border-dashed border-gold bg-gold/15 px-4 py-3 text-sm text-gold-foreground"
        >
          <p className="font-semibold">Demo mode — no SMS is sent</p>

          <p>
            Your code is{" "}
            <span
              data-testid="demo-otp-code"
              className="font-mono text-base font-bold tracking-widest"
            >
              {sentCode}
            </span>
          </p>
        </div>
      ) : null}

      <div className="space-y-2">
        <InputOTP
          maxLength={OTP_LENGTH}
          value={code}
          onChange={(value) => {
            setCode(value.replace(/\D/g, ""));
            setError(undefined);
          }}
          disabled={isVerifying || isResending}
          inputMode="numeric"
          autoComplete="one-time-code"
          autoFocus
          aria-label="One-time code"
          aria-invalid={error ? true : undefined}
          aria-describedby={error ? "otp-error" : undefined}
          containerClassName="justify-between"
        >
          <InputOTPGroup className="w-full justify-between gap-2">
            {Array.from({ length: OTP_LENGTH }, (_, index) => (
              <InputOTPSlot
                key={index}
                index={index}
                className="h-13 w-full max-w-13 rounded-md border border-input bg-card text-xl font-semibold first:rounded-l-md last:rounded-r-md"
              />
            ))}
          </InputOTPGroup>
        </InputOTP>

        <FieldError id="otp-error" message={error} />
      </div>

      <Button
        type="submit"
        size="lg"
        className="h-12 w-full text-base"
        disabled={
          code.length !== OTP_LENGTH ||
          isVerifying ||
          isResending
        }
      >
        <ShieldCheck />
        {isVerifying ? "Verifying..." : "Verify and continue"}
      </Button>

      <p className="text-center text-sm text-muted-foreground" aria-live="polite">
        {secondsLeft > 0 ? (
          <>Resend code in {secondsLeft}s</>
        ) : (
          <>
            Didn't get it?{" "}
            <button
              type="button"
              onClick={resendCode}
              disabled={isResending || isVerifying}
              className="rounded-sm font-semibold text-primary underline-offset-4 hover:underline focus-visible:outline-hidden focus-visible:ring-2 focus-visible:ring-ring disabled:opacity-50"
            >
              {isResending ? "Sending..." : "Resend code"}
            </button>
          </>
        )}
      </p>
    </form>
  );
}

