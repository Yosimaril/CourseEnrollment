import type { BaseTimestamp } from "./base";
import { CoursePlanItemStatusEnum } from "../constants/coursePlanItemStatusEnum";
import type { Course } from "./course";

export interface CoursePlanItem extends BaseTimestamp {
    ulid: string;
    coursePlanId: number;
    courseId: number;
    status: CoursePlanItemStatusEnum;
    remarks?: string | null;
    course?: Course;
}
