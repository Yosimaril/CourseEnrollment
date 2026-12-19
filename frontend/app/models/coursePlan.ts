import type { BaseId } from "./base";
import type { BaseTimestamp } from "./base";
import { CoursePlanStatusEnum } from "../constants/coursePlanStatusEnum";
import type { CoursePlanItem } from "./coursePlanItem";
import type { Student } from "./student";

export interface CoursePlan extends BaseId, BaseTimestamp {
    ulid: string;
    studentId: number;
    status: CoursePlanStatusEnum;
    student?: Student;
    items: CoursePlanItem[];
}
