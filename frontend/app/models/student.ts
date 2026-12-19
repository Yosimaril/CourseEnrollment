import type { BaseId } from "./base";
import type { BaseTimestamp } from "./base";
import type { CoursePlan } from "./coursePlan";

export interface Student extends BaseId, BaseTimestamp {
    username: string;
    email: string;
    nrp: string;
    maxCredits: number;
    coursePlans?: CoursePlan[];
}

export interface StudentCreate {
    nrp: string;
    username: string;
    email: string;
    password: string;
    max_credits?: number;
}

export interface StudentUpdate {
    nrp?: string;
    username?: string;
    email?: string;
    password?: string;
    max_credits?: number;
}
