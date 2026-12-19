import { z } from "zod";
import { BaseIdDto } from "./baseIdDto";
import { BaseTimestampDto } from "./baseTimestampDto";
import { CoursePlanStatusEnum } from "../constants/coursePlanStatusEnum";
import { StudentDtoSchema, type StudentDto } from "./studentDto";
import { CoursePlanItemDtoSchema, type CoursePlanItemDto } from "./coursePlanItemDto";

const CoursePlanBaseDtoSchema = BaseIdDto.merge(BaseTimestampDto).extend({
    ulid: z.string(),
    student_id: z.number(),
    status: z.enum(CoursePlanStatusEnum),
    course_plan_items: z.array(CoursePlanItemDtoSchema).default([]),
});

export type CoursePlanDto = z.infer<typeof CoursePlanBaseDtoSchema> & {
    student?: StudentDto;
    course_plan_items: CoursePlanItemDto[];
};

export const CoursePlanDtoSchema: z.ZodType<CoursePlanDto> = CoursePlanBaseDtoSchema.extend({
    student: z.lazy(() => StudentDtoSchema).optional(),
});
