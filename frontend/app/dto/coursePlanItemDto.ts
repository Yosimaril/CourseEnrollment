import { z } from "zod";
import { BaseTimestampDto } from "./baseTimestampDto";
import { CoursePlanItemStatusEnum } from "../constants/coursePlanItemStatusEnum";
import { CourseDtoSchema } from "./courseDto";

export const CoursePlanItemDtoSchema = BaseTimestampDto.extend({
    ulid: z.string(),
    course_plan_id: z.string(),
    course_id: z.string(),
    status: z.enum(CoursePlanItemStatusEnum),
    remarks: z.string().nullable().optional(),
    course: CourseDtoSchema.optional(),
});

export type CoursePlanItemDto = z.infer<typeof CoursePlanItemDtoSchema>;
