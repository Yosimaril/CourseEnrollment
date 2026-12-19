import type { BaseTimestamp } from "./base";
import { CoursePlanItemStatusEnum } from "../constants/coursePlanItemStatusEnum";
import type { Course } from "./course";

export interface CoursePlanItem extends BaseTimestamp {
    ulid: string;
    coursePlanId: string;
    courseId: string;
    status: CoursePlanItemStatusEnum;
    remarks?: string | null;
    course?: Course;
}
