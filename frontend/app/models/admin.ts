import type { BaseId } from "./base";
import type { BaseTimestamp } from "./base";

export interface Admin extends BaseId, BaseTimestamp {
    ulid: string;
    username: string;
    email: string;
}
