import { z } from "zod";
import { BaseIdDto } from "./baseIdDto";
import { BaseTimestampDto } from "./baseTimestampDto";
import { CoursePlanDtoSchema, type CoursePlanDto } from "./coursePlanDto";

const StudentBaseDtoSchema = BaseIdDto.merge(BaseTimestampDto).extend({
    username: z.string(),
    email: z.email(),
    nrp: z.string(),
    max_credits: z.number().optional(),
});

export type StudentDto = z.infer<typeof StudentBaseDtoSchema> & {
    course_plans?: CoursePlanDto[];
};

export const StudentDtoSchema: z.ZodType<StudentDto> = StudentBaseDtoSchema.extend({
    course_plans: z.array(z.lazy(() => CoursePlanDtoSchema)).optional(),
});
