const API_BASE_URL = (
    import.meta.env.BACK_URL || "https://kyc-demo-back.onrender.com"
).replace(/\/+$/, "")

type APIResponse<T> = {
    success: boolean;
    message: string;
    data?: T;
};

export type InvestorType = "INDIVIDUAL" | "CORPORATE";

export type SendOTPResponse = {
    mobileNumber: string;
    otp?: string;
    expiresIn: number;
    resendAfterSeconds: number;
}

export type VerifySignupResponse = {
    verified: boolean;
    signupVerificationToken: string;

}

export type CompleteSignupResponse = {
    investorId: number;
    mobileNumber: string;
    investorType: InvestorType;
    kycStatus: string;
    accessToken: string;
    tokenType: string;
    expiresIn: number;
}

export type VerifyLoginResponse = {
    authenticated : boolean;
    investorId : number;
    mobileNumber : string;
    investorType : InvestorType;
    kycStatus : string;
    accessToken : string;
    tokenType : string;
    expiresIn: number;
}

export type AuthenticatedSession = {
    investorId : number;
    mobile : string;
    investorType : InvestorType;
    kycStatus : string;
    accessToken : string;
    tokenType : string;
    expiresIn : number;   
};


export class APIError extends Error{
    readonly status: number;

    constructor(
        message : string,
        status : number,
    ){
        super(message);
        this.name = "API Error";
        this.status = status;
    }
}

async function apiRequest<T>(
  endpoint: string,
  body: Record<string, unknown>,
): Promise<T> {
  let response: Response;

  try {
    response = await fetch(`${API_BASE_URL}${endpoint}`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Accept: "application/json",
      },
      body: JSON.stringify(body),
    });
  } catch {
    throw new APIError(
      "Unable to connect to the server. Please try again.",
      0,
    );
  }

  let result: APIResponse<T>;

  try {
    result = (await response.json()) as APIResponse<T>;
  } catch {
    throw new APIError(
      "The server returned an invalid response.",
      response.status,
    );
  }

  if (!response.ok || !result.success || result.data === undefined) {
    throw new APIError(
      result.message || "Something went wrong. Please try again.",
      response.status,
    );
  }

  return result.data;
}

// Convert frontend investor types to backend investor types.
export function toBackendInvestorType(
  type: "individual" | "non_individual",
): InvestorType {
  return type === "individual" ? "INDIVIDUAL" : "CORPORATE";
}

export const authAPI = {
  sendSignupOTP(
    mobileNumber: string,
    investorType: "individual" | "non_individual",
  ) {
    return apiRequest<SendOTPResponse>(
      "/api/v1/auth/sign-up/send-otp",
      {
        mobileNumber,
        investorType: toBackendInvestorType(investorType),
      },
    );
  },

  verifySignupOTP(mobileNumber: string, otp: string) {
    return apiRequest<VerifySignupResponse>(
      "/api/v1/auth/sign-up/verify-otp",
      {
        mobileNumber,
        otp,
      },
    );
  },

  completeSignup(signupVerificationToken: string) {
    return apiRequest<CompleteSignupResponse>(
      "/api/v1/auth/sign-up/complete",
      {
        signupVerificationToken,
      },
    );
  },

  sendLoginOTP(mobileNumber: string) {
    return apiRequest<SendOTPResponse>(
      "/api/v1/auth/login/send-otp",
      {
        mobileNumber,
      },
    );
  },

  verifyLoginOTP(mobileNumber: string, otp: string) {
    return apiRequest<VerifyLoginResponse>(
      "/api/v1/auth/login/verify-otp",
      {
        mobileNumber,
        otp,
      },
    );
  },
};
