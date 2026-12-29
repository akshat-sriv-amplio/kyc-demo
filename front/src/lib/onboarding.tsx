import { z } from "zod";

export const INVESTOR_TYPES = [
  { value: "individual", label: "Individual" },
  { value: "non_individual", label: "Non-Individual" },
] as const;

export const GENDERS = [
  { value: "male", label: "Male" },
  { value: "female", label: "Female" },
  { value: "other", label: "Other" },
] as const;

export const ACCOUNT_TYPES = [
  { value: "savings", label: "Savings account" },
  { value: "current", label: "Current account" },
] as const;

export const INDIAN_STATES = [
  "Andaman and Nicobar Islands",
  "Andhra Pradesh",
  "Arunachal Pradesh",
  "Assam",
  "Bihar",
  "Chandigarh",
  "Chhattisgarh",
  "Dadra and Nagar Haveli and Daman and Diu",
  "Delhi",
  "Goa",
  "Gujarat",
  "Haryana",
  "Himachal Pradesh",
  "Jammu and Kashmir",
  "Jharkhand",
  "Karnataka",
  "Kerala",
  "Ladakh",
  "Lakshadweep",
  "Madhya Pradesh",
  "Maharashtra",
  "Manipur",
  "Meghalaya",
  "Mizoram",
  "Nagaland",
  "Odisha",
  "Puducherry",
  "Punjab",
  "Rajasthan",
  "Sikkim",
  "Tamil Nadu",
  "Telangana",
  "Tripura",
  "Uttar Pradesh",
  "Uttarakhand",
  "West Bengal",
] as const;

export const OTP_LENGTH = 6;
export const OTP_RESEND_SECONDS = 30;

export const DOCUMENT_EXTENSIONS = ["pdf", "jpg", "jpeg", "png"] as const;
export const DOCUMENT_MIME_TYPES = ["application/pdf", "image/jpeg", "image/png"];
export const DOCUMENT_ACCEPT = ".pdf,.jpg,.jpeg,.png,application/pdf,image/jpeg,image/png";
export const MAX_DOCUMENT_BYTES = 5 * 1024 * 1024;

export const investorTypeSchema = z.enum(["individual", "non_individual"], {
  message: "Select the type of investor",
});
export type InvestorType = z.infer<typeof investorTypeSchema>;

export const mobileSchema = z
  .string()
  .trim()
  .regex(/^[6-9]\d{9}$/, "Enter a valid 10-digit mobile number");

export const signUpSchema = z.object({
  mobile: mobileSchema,
  investorType: investorTypeSchema,
});

export const loginSchema = z.object({ mobile: mobileSchema }); 

/** True when the file is a PDF, JPG, JPEG or PNG, judged by extension and (when present) MIME type. */
export function isAllowedDocument(file: { name: string; type: string }): boolean {
  const extension = file.name.split(".").pop()?.toLowerCase() ?? "";
  const extensionOk = (DOCUMENT_EXTENSIONS as readonly string[]).includes(extension);
  const mimeOk = file.type === "" || DOCUMENT_MIME_TYPES.includes(file.type);
  return file.name.includes(".") && extensionOk && mimeOk;
}

const documentSchema = z
  .custom<File>((value) => typeof File !== "undefined" && value instanceof File, {
    message: "Upload this document",
  })
  .refine((file) => isAllowedDocument(file), "Only PDF, JPG, JPEG or PNG files are allowed")
  .refine((file) => file.size > 0, "This file is empty")
  .refine((file) => file.size <= MAX_DOCUMENT_BYTES, "File must be 5 MB or smaller");

function isPastDate(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
  const date = new Date(`${value}T00:00:00`);
  if (Number.isNaN(date.getTime())) return false;
  const today = new Date();
  today.setHours(0, 0, 0, 0);
  return date.getTime() < today.getTime() && date.getFullYear() >= 1900;
}

export const personalSchema = z.object({
  name: z
    .string()
    .trim()
    .min(2, "Enter the full name")
    .max(100, "Name must be 100 characters or fewer")
    .regex(/^[\p{L}\p{M} .'&-]+$/u, "Name can only contain letters and spaces"),
  pan: z
    .string()
    .trim()
    .toUpperCase()
    .regex(/^[A-Z]{5}[0-9]{4}[A-Z]$/, "Enter a valid PAN, e.g. ABCDE1234F"),
  dateOfBirth: z
    .string()
    .min(1, "Select the date of birth")
    .refine(isPastDate, "Enter a valid date in the past"),
  gender: z.enum(["male", "female", "other"], { message: "Select a gender" }),
  addressLine1: z
    .string()
    .trim()
    .min(3, "Enter address line 1")
    .max(120, "Address line must be 120 characters or fewer"),
  addressLine2: z.string().trim().max(120, "Address line must be 120 characters or fewer"),
  city: z
    .string()
    .trim()
    .min(2, "Enter the city")
    .max(60, "City must be 60 characters or fewer")
    .regex(/^[\p{L}\p{M} .'-]+$/u, "City can only contain letters and spaces"),
  state: z.enum(INDIAN_STATES, { message: "Select a state" }),
  pinCode: z
    .string()
    .trim()
    .regex(/^[1-9]\d{5}$/, "Enter a valid 6-digit pin code"),
  panFront: documentSchema,
  aadhaarFront: documentSchema,
  aadhaarBack: documentSchema,
});

export const bankSchema = z.object({
  accountNumber: z
    .string()
    .trim()
    .regex(/^\d{9,18}$/, "Account number must be 9 to 18 digits"),
  ifsc: z
    .string()
    .trim()
    .toUpperCase()
    .regex(/^[A-Z]{4}0[A-Z0-9]{6}$/, "Enter a valid IFSC code, e.g. HDFC0001234"),
  accountHolderName: z
    .string()
    .trim()
    .min(2, "Enter the account holder name")
    .max(100, "Name must be 100 characters or fewer")
    .regex(/^[\p{L}\p{M} .'&-]+$/u, "Name can only contain letters and spaces"),
  accountType: z.enum(["savings", "current"], { message: "Select the account type" }),
});

export const detailsSchema = z.object({ ...personalSchema.shape, ...bankSchema.shape });
export type DetailsInput = z.input<typeof detailsSchema>;
export type DetailsOutput = z.output<typeof detailsSchema>;

export function maskMobile(mobile: string): string {
  return `+91 ${mobile.slice(0, 2)}•••• ${mobile.slice(-4)}`;
}

export function maskAccountNumber(accountNumber: string): string {
  return `${"•".repeat(Math.max(accountNumber.length - 4, 0))}${accountNumber.slice(-4)}`;
}

export function investorTypeLabel(
  type: InvestorType | "INDIVIDUAL" | "CORPORATE",
): string {
  if (type === "INDIVIDUAL" || type === "individual") {
    return "Individual";
  }

  if (type === "CORPORATE" || type === "non_individual") {
    return "Non-Individual";
  }

  return type;
}

export function formatFileSize(bytes: number): string {
  if (bytes < 1024 * 1024) return `${Math.max(1, Math.round(bytes / 1024))} KB`;
  return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
}

/** A random numeric one-time code. Call from an event handler or effect, never during render. */
export function generateOtp(): string {
  const buffer = new Uint32Array(1);
  crypto.getRandomValues(buffer);
  return String((buffer[0] ?? 0) % 10 ** OTP_LENGTH).padStart(OTP_LENGTH, "0");
}
