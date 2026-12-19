import type { BaseId } from "./base";
import type { BaseTimestamp } from "./base";

export interface Course extends BaseId, BaseTimestamp {
    code: string;
    name: string;
    credits: number;
}
