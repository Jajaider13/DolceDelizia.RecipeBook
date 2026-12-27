import { apiRequest } from "../../api/client";

export interface UpdateStatus {
  current_version: string;
  latest_version?: string;
  update_available: boolean;
  offline: boolean;
  release_name?: string;
  release_notes?: string;
  release_url?: string;
  published_at?: string;
  asset_name?: string;
  asset_url?: string;
  asset_size?: number;
  has_checksum: boolean;
  checked_at: string;
  message?: string;
}

export interface ApplyUpdateResult {
  downloaded_path: string;
  checksum_verified: boolean;
  launched: boolean;
  should_quit: boolean;
  message: string;
}

export const updaterApi = {
  check: (): Promise<UpdateStatus> =>
    apiRequest<UpdateStatus>("/system/update/check"),

  apply: (): Promise<ApplyUpdateResult> =>
    apiRequest<ApplyUpdateResult>("/system/update/apply", {
      method: "POST",
    }),
};
