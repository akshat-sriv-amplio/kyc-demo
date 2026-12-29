// import { zodResolver } from "@hookform/resolvers/zod";

// import {Link,useNavigate} from "react-router";
// import { ArrowRight, Building2, User } from "lucide-react";
// import { useState } from "react";
// import { useForm } from "react-hook-form";
// import type { z } from "zod";

// import { AuthShell } from "../components/onboarding/auth-shell";
// import { ChoiceCards } from "../components/onboarding/choice-cards";
// import { describedBy , Field } from "../components/onboarding/field";
// import { MobileInput } from "../components/onboarding/mobile-input";
// import { OtpVerify } from "../components/onboarding/otp-verify";

// import { Button } from "../components/ui/button";

// import { signUpSchema } from "../lib/onboarding";
// import { startSession } from "../lib/session";

// const INVESTOR_CHOICES = [
//   { value: "individual", label: "Individual", description: "Investing for yourself", icon: User },
//   {
//     value: "non_individual",
//     label: "Non-Individual",
//     description: "Company, HUF, trust, LLP",
//     icon: Building2,
//   },
// ];

// type SignUpInput = z.input<typeof signUpSchema>;
// type SignUpOutput = z.output<typeof signUpSchema>;

// function SignUp() {
//   const navigate = useNavigate();
//   const [pending, setPending] = useState<SignUpOutput | null>(null);
//   const {
//     register,
//     handleSubmit,
//     formState: { errors },
//   } = useForm<SignUpInput, unknown, SignUpOutput>({
//     resolver: zodResolver(signUpSchema),
//     defaultValues: { mobile: "" },
//   });

//   return (
//     <AuthShell activeStep={0} headline="Start with your mobile number.">
//       <title>Sign up</title>
//       <meta
//         name="description"
//         content="Create your investor account with your mobile number and investor type, verified by a one-time code."
//       />
//       <meta property="og:title" content="Sign up" />
//       <meta
//         property="og:description"
//         content="Create your investor account with your mobile number and investor type, verified by a one-time code."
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
//         <form
//           onSubmit={handleSubmit((values) => setPending(values))}
//           noValidate
//           className="space-y-6"
//         >
//           <div>
//             <h1 className="text-3xl font-medium">Create your account</h1>
//             <p className="mt-2 text-muted-foreground">
//               We'll send a one-time code to verify your number.
//             </p>
//           </div>

//           <Field id="mobile" label="Mobile number" error={errors.mobile?.message}>
//             <MobileInput
//               id="mobile"
//               {...describedBy("mobile", errors.mobile?.message)}
//               {...register("mobile")}
//             />
//           </Field>

//           <ChoiceCards
//             id="investorType"
//             legend="Type of investor"
//             choices={INVESTOR_CHOICES}
//             registration={register("investorType")}
//             error={errors.investorType?.message}
//           />

//           <Button type="submit" size="lg" className="h-12 w-full text-base">
//             Send OTP <ArrowRight />
//           </Button>

//           <p className="text-center text-sm text-muted-foreground">
//             Already have an account?{" "}
//             <Link
//               to="/login"
//               className="font-semibold text-primary underline-offset-4 hover:underline"
//             >
//               Log in
//             </Link>
//           </p>
//         </form>
//       )}
//     </AuthShell>
//   );
// }

// export default SignUp;



import { zodResolver } from "@hookform/resolvers/zod";
import { Link, useNavigate } from "react-router";
import { ArrowRight, Building2, User } from "lucide-react";
import { useState } from "react";
import { useForm } from "react-hook-form";
import type { z } from "zod";

import { AuthShell } from "../components/onboarding/auth-shell";
import { ChoiceCards } from "../components/onboarding/choice-cards";
import { describedBy, Field } from "../components/onboarding/field";
import { MobileInput } from "../components/onboarding/mobile-input";
import { OtpVerify } from "../components/onboarding/otp-verify";

import { Button } from "../components/ui/button";

import { authAPI } from "../apis/auth.api";
import type { SendOTPResponse } from "../apis/auth.api";

import { signUpSchema } from "../lib/onboarding";
import { startSession } from "../lib/session";

const INVESTOR_CHOICES = [
  {
    value: "individual",
    label: "Individual",
    description: "Investing for yourself",
    icon: User,
  },
  {
    value: "non_individual",
    label: "Non-Individual",
    description: "Company, HUF, trust, LLP",
    icon: Building2,
  },
];

type SignUpInput = z.input<typeof signUpSchema>;
type SignUpOutput = z.output<typeof signUpSchema>;

type PendingSignup = SignUpOutput & SendOTPResponse;

function SignUp() {
  const navigate = useNavigate();

  const [pending, setPending] = useState<PendingSignup | null>(null);
  const [isSending, setIsSending] = useState(false);
  const [formError, setFormError] = useState<string | undefined>();

  const {
    register,
    handleSubmit,
    formState: { errors },
  } = useForm<SignUpInput, unknown, SignUpOutput>({
    resolver: zodResolver(signUpSchema),
    defaultValues: { mobile: "" },
  });

  // Step 1: Request signup OTP from the backend.
  async function onSubmit(values: SignUpOutput) {
    setFormError(undefined);
    setIsSending(true);

    try {
      const response = await authAPI.sendSignupOTP(
        values.mobile,
        values.investorType,
      );

      // Show OTP screen only after the backend successfully sends the OTP.
      setPending({
        ...values,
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

  // Steps 2 and 3: Verify OTP, then complete signup.
  async function verifyOTP(otp: string) {
    if (!pending) {
      throw new Error("Signup session not found. Please try again.");
    }

    const verification = await authAPI.verifySignupOTP(
      pending.mobile,
      otp,
    );

    if (!verification.verified) {
      throw new Error("OTP verification failed. Please try again.");
    }

    const signup = await authAPI.completeSignup(
      verification.signupVerificationToken,
    );

    // Step 4: Store the authenticated session and backend-issued JWT.
    startSession({
      investorId: signup.investorId,
      mobile: signup.mobileNumber,
      investorType: signup.investorType,
      kycStatus: signup.kycStatus,
      accessToken: signup.accessToken,
      tokenType: signup.tokenType,
      expiresIn: signup.expiresIn,
    });

    // Step 5: Navigate to the KYC details page.
    void navigate("/fill-details");
  }

  // Resend signup OTP using the same mobile number and investor type.
  async function resendOTP() {
    if (!pending) {
      throw new Error("Signup session not found. Please try again.");
    }

    const response = await authAPI.sendSignupOTP(
      pending.mobile,
      pending.investorType,
    );

    return {
      otp: response.otp,
      resendAfterSeconds: response.resendAfterSeconds,
    };
  }

  return (
    <AuthShell activeStep={0} headline="Start with your mobile number.">
      <title>Sign up</title>
      <meta
        name="description"
        content="Create your investor account with your mobile number and investor type, verified by a one-time code."
      />
      <meta property="og:title" content="Sign up" />
      <meta
        property="og:description"
        content="Create your investor account with your mobile number and investor type, verified by a one-time code."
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
            <h1 className="text-3xl font-medium">Create your account</h1>
            <p className="mt-2 text-muted-foreground">
              We'll send a one-time code to verify your number.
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

          <ChoiceCards
            id="investorType"
            legend="Type of investor"
            choices={INVESTOR_CHOICES}
            registration={register("investorType")}
            error={errors.investorType?.message}
          />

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
            Already have an account?{" "}
            <Link
              to="/login"
              className="font-semibold text-primary underline-offset-4 hover:underline"
            >
              Log in
            </Link>
          </p>
        </form>
      )}
    </AuthShell>
  );
}

export default SignUp;
