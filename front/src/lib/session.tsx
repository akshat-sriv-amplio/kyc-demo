
import { z } from "zod";

import type { AuthenticatedSession } from "../apis/auth.api";
// import type { InvestorType } from "./onboarding";

// Browser-only storage for the onboarding flow.
const SESSION_KEY = "arthaa.session";
const SUBMISSION_KEY = "arthaa.submission";

// The backend returns mobile numbers in E.164 format,
// for example +919876543210, so don't use the 10-digit form schema here.
const sessionSchema = z.object({
  investorId: z.number().int().positive(),
  mobile: z.string().min(1),
  investorType: z.enum(["INDIVIDUAL", "CORPORATE"]),
  kycStatus: z.string(),
  accessToken: z.string().min(1),
  tokenType: z.string(),
  expiresIn: z.number().positive(),
});

export type OnboardingSession = z.infer<typeof sessionSchema>;

const submissionSchema = z.object({
  name: z.string(),
  pan: z.string(),
  city: z.string(),
  state: z.string(),
  accountNumber: z.string(),
  ifsc: z.string(),
  accountType: z.string(),
  documents: z.array(z.string()),
});

export type Submission = z.infer<typeof submissionSchema>;

function read<T>(storage: Storage, key: string, schema: z.ZodType<T>): T | null {
  try {
    const raw = storage.getItem(key);

    if (!raw) return null;

    const parsed = schema.safeParse(JSON.parse(raw));

    return parsed.success ? parsed.data : null;
  } catch {
    return null;
  }
}

function write(storage: Storage, key: string, value: unknown) {
  try {
    storage.setItem(key, JSON.stringify(value));
  } catch {
    // Storage can be unavailable (private mode, quota).
  }
}

export function getSession(): OnboardingSession | null {
  return read(sessionStorage, SESSION_KEY, sessionSchema);
}

/**
 * Stores the authenticated investor session returned by the backend.
 * This includes the server-issued JWT.
 */
export function startSession(session: AuthenticatedSession) {
  write(sessionStorage, SESSION_KEY, session);
}

export function getAccessToken(): string | null {
  return getSession()?.accessToken ?? null;
}

export function getSubmission(): Submission | null {
  return read(sessionStorage, SUBMISSION_KEY, submissionSchema);
}

export function saveSubmission(submission: Submission) {
  write(sessionStorage, SUBMISSION_KEY, submission);
}

export function endSession() {
  try {
    sessionStorage.removeItem(SESSION_KEY);
    sessionStorage.removeItem(SUBMISSION_KEY);
  } catch {
    // Nothing to clear.
  }
}
