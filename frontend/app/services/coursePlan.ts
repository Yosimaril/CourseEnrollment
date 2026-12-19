import { z } from "zod";
import type { CoursePlanItemStatusEnum } from "~/constants/coursePlanItemStatusEnum";
import { CoursePlanDtoSchema, type CoursePlanDto } from "~/dto/coursePlanDto";
import { CoursePlanMapper } from "~/mapper/coursePlanMapper";
import type { CoursePlan } from "~/models/coursePlan";

export const CoursePlanService = {
    async getMyCoursePlan(): Promise<CoursePlan> {
        const { $api } = useNuxtApp();
        const response = await $api<CoursePlanDto>("/student/course-plan");
        return CoursePlanMapper.toModel(CoursePlanDtoSchema.parse(response));
    },

    async getMyCoursePlans(): Promise<CoursePlan[]> {
        const { $api } = useNuxtApp();
        const response = await $api<CoursePlanDto[]>("/student/course-plans");
        return z.array(CoursePlanDtoSchema).parse(response).map(CoursePlanMapper.toModel);
    },

    async submitMyCoursePlan(): Promise<CoursePlan> {
        const { $api } = useNuxtApp();
        const response = await $api<CoursePlanDto>("/student/course-plan/submit", {
            method: "POST",
        });
        return CoursePlanMapper.toModel(CoursePlanDtoSchema.parse(response));
    },

    async cancelMyCoursePlan(id: number) {
        const { $api } = useNuxtApp();
        return await $api(`/student/course-plans/${id}`, {
            method: "DELETE",
        });
    },

    async getPendingCoursePlans(): Promise<CoursePlan[]> {
        const { $api } = useNuxtApp();
        const response = await $api<CoursePlanDto[]>("/admin/course-plans?status=PENDING_REVIEW");
        return z.array(CoursePlanDtoSchema).parse(response).map(CoursePlanMapper.toModel);
    },

    async reviewCoursePlan(
        id: number,
        payload: {
            item_status: CoursePlanItemStatusEnum;
            course_ids?: number[];
        },
    ): Promise<CoursePlan> {
        const { $api } = useNuxtApp();
        const response = await $api<CoursePlanDto>(`/admin/course-plans/${id}/review`, {
            method: "PUT",
            body: payload,
        });
        return CoursePlanMapper.toModel(CoursePlanDtoSchema.parse(response));
    },
};
