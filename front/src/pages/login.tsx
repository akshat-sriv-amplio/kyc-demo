// import { zodResolver } from "@hookform/resolvers/zod";
// import {Link,useNavigate} from "react-router";

// import { ArrowRight } from "lucide-react";
// import { useState } from "react";
// import { useForm } from "react-hook-form";
// import type { z } from "zod";

// import { AuthShell } from "../components/onboarding/auth-shell";
// import { describedBy, Field } from "../components/onboarding/field";
// import { MobileInput } from "../components/onboarding/mobile-input";
// import { OtpVerify } from "../components/onboarding/otp-verify";
// import { Button } from "../components/ui/button";

// import { loginSchema, type InvestorType } from "../lib/onboarding";
// import { findAccount, startSession } from "../lib/session";

// type LoginValues = z.infer<typeof loginSchema>;

// function Login() {
//   const navigate = useNavigate();
//   const [pending, setPending] = useState<{ mobile: string; investorType: InvestorType } | null>(
//     null,
//   );
//   const {
//     register,
//     handleSubmit,
//     setError,
//     formState: { errors },
//   } = useForm<LoginValues>({ resolver: zodResolver(loginSchema), defaultValues: { mobile: "" } });

//   function onSubmit({ mobile }: LoginValues) {
//     const investorType = findAccount(mobile);
//     if (!investorType) {
//       setError("mobile", {
//         message: "We couldn't find an account for this number. Sign up first.",
//       });
//       return;
//     }
//     setPending({ mobile, investorType });
//   }

//   return (
//     <AuthShell activeStep={0} headline="Welcome back. Pick up where you left off.">
//       <title>Log in</title>
//       <meta
//         name="description"
//         content="Log in to your investor account with your mobile number and a one-time code."
//       />
//       <meta property="og:title" content="Log in — Arthaa" />
//       <meta
//         property="og:description"
//         content="Log in to your investor account with your mobile number and a one-time code."
//       />
//       <meta property="og:type" content="website" />
//       <meta name="twitter:card" content="summary" />
//       {pending ? (
//         <OtpVerify
//           mobile={pending.mobile}
//           onChangeNumber={() => setPending(null)}
//           onVerified={() => {
//             startSession(pending);
//             void navigate("/fill-details");
//           }}
//         />
//       ) : (
//         <form onSubmit={handleSubmit(onSubmit)} noValidate className="space-y-6">
//           <div>
//             <h1 className="text-3xl font-medium">Log in</h1>
//             <p className="mt-2 text-muted-foreground">
//               Enter your registered mobile number and we'll send you a one-time code.
//             </p>
//           </div>

//           <Field id="mobile" label="Mobile number" error={errors.mobile?.message}>
//             <MobileInput
//               id="mobile"
//               {...describedBy("mobile", errors.mobile?.message)}
//               {...register("mobile")}
//             />
//           </Field>

//           <Button type="submit" size="lg" className="h-12 w-full text-base">
//             Send OTP <ArrowRight />
//           </Button>

//           <p className="text-center text-sm text-muted-foreground">
//             New to Arthaa?{" "}
//             <Link
//               to="/sign-up"
//               className="font-semibold text-primary underline-offset-4 hover:underline"
//             >
//               Sign up
//             </Link>
//           </p>
//         </form>
//       )}
//     </AuthShell>
//   );
// }

// export default Login;


import { zodResolver } from "@hookform/resolvers/zod";
import { Link, useNavigate } from "react-router";

import { ArrowRight } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import type { z } from "zod";

import { AuthShell } from "../components/onboarding/auth-shell";
import { describedBy, Field } from "../components/onboarding/field";
import { MobileInput } from "../components/onboarding/mobile-input";
import { OtpVerify } from "../components/onboarding/otp-verify";
import { Button } from "../components/ui/button";

import { authAPI } from "../apis/auth.api";
import type { SendOTPResponse } from "../apis/auth.api";

import { loginSchema } from "../lib/onboarding";
import { startSession } from "../lib/session";

type LoginValues = z.infer<typeof loginSchema>;

type PendingLogin = {
  mobile: string;
} & SendOTPResponse;

function Login() {
  const navigate = useNavigate();

  const [pending, setPending] = useState<PendingLogin | null>(null);
  const [isSending, setIsSending] = useState(false);
  const [formError, setFormError] = useState<string | undefined>();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<LoginValues>({
    resolver: zodResolver(loginSchema),
    defaultValues: { mobile: "" },
  });

  // Step 1: Request login OTP from the backend.
  async function onSubmit({ mobile }: LoginValues) {
    setFormError(undefined);
    setIsSending(true);

    try {
      const response = await authAPI.sendLoginOTP(mobile);

      // Display OTP screen only after successful backend response.
      setPending({
        mobile,
        ...response,
      });
    } catch (error) {
      setFormError(
        error instanceof Error
          ? error.message
          : "Unable to send OTP. Please try again.",
      );
    } finally {
      setIsSending(false);
    }
  }

  // Step 2: Verify login OTP and receive authenticated investor details.
  async function verifyOTP(otp: string) {
    if (!pending) {
      throw new Error("Login session not found. Please try again.");
    }

    const response = await authAPI.verifyLoginOTP(
      pending.mobile,
      otp,
    );

    if (!response.authenticated) {
      throw new Error("Login verification failed. Please try again.");
    }

    // Step 3: Store backend-issued JWT and investor information.
    startSession({
      investorId: response.investorId,
      mobile: response.mobileNumber,
      investorType: response.investorType,
      kycStatus: response.kycStatus,
      accessToken: response.accessToken,
      tokenType: response.tokenType,
      expiresIn: response.expiresIn,
    });

    // Step 4: Navigate to KYC details.
    void navigate("/fill-details");
  }

  // Resend login OTP through the backend.
  async function resendOTP() {
    if (!pending) {
      throw new Error("Login session not found. Please try again.");
    }

    const response = await authAPI.sendLoginOTP(pending.mobile);

    return {
      otp: response.otp,
      resendAfterSeconds: response.resendAfterSeconds,
    };
  }

  return (
    <AuthShell activeStep={0} headline="Welcome back. Pick up where you left off.">
      <title>Log in</title>
      <meta
        name="description"
        content="Log in to your investor account with your mobile number and a one-time code."
      />
      <meta property="og:title" content="Log in — Arthaa" />
      <meta
        property="og:description"
        content="Log in to your investor account with your mobile number and a one-time code."
      />
      <meta property="og:type" content="website" />
      <meta name="twitter:card" content="summary" />

      {pending ? (
        <OtpVerify
          mobile={pending.mobile}
          initialOtp={pending.otp}
          resendAfterSeconds={pending.resendAfterSeconds}
          onVerify={verifyOTP}
          onResend={resendOTP}
          onChangeNumber={() => {
            setPending(null);
            setFormError(undefined);
          }}
        />
      ) : (
        <form
          onSubmit={handleSubmit(onSubmit)}
          noValidate
          className="space-y-6"
        >
          <div>
            <h1 className="text-3xl font-medium">Log in</h1>
            <p className="mt-2 text-muted-foreground">
              Enter your registered mobile number and we'll send you a one-time code.
            </p>
          </div>

          <Field
            id="mobile"
            label="Mobile number"
            error={errors.mobile?.message}
          >
            <MobileInput
              id="mobile"
              {...describedBy("mobile", errors.mobile?.message)}
              {...register("mobile")}
            />
          </Field>

          {formError ? (
            <p role="alert" className="text-sm text-destructive">
              {formError}
            </p>
          ) : null}

          <Button
            type="submit"
            size="lg"
            className="h-12 w-full text-base"
            disabled={isSending}
          >
            {isSending ? "Sending OTP..." : "Send OTP"}
            {!isSending ? <ArrowRight /> : null}
          </Button>

          <p className="text-center text-sm text-muted-foreground">
            Don't have an Account ?{" "}
            <Link
              to="/sign-up"
              className="font-semibold text-primary underline-offset-4 hover:underline"
            >
              Sign up
            </Link>
          </p>
        </form>
      )}
    </AuthShell>
  );
}

export default Login;
