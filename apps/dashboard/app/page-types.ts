export type Candidate = {
  Model: string;
  Provider: string;
  State: string;
  Estimate: number;
  Rank?: number;
  Score?: number;
  Excluded?: string;
  Outcome?: string;
};
export type Decision = {
  Requested: string;
  Strategy: string;
  LocalOnly: boolean;
  Candidates: Candidate[];
};
export type Row = {
  ID: string;
  Decision?: Decision;
  Model: string;
  Provider: string;
  Status: string;
  At: string;
  MS: number;
  TTFT: number;
  Cost: number;
  Reserved: number;
  Reason: string;
  Trace: string;
  Valid: boolean;
  Usage: { prompt_tokens: number; completion_tokens: number };
  Attempt: number;
  Confirmed: boolean;
};
