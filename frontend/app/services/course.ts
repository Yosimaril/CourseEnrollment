import { z } from "zod";
import { CourseDtoSchema, type CourseDto } from "~/dto/courseDto";
import { CourseMapper } from "~/mapper/courseMapper";
import type { Course } from "~/models/course";

export const CourseService = {
    async getCourses(): Promise<Course[]> {
        const { $api } = useNuxtApp();
        const response = await $api<CourseDto[]>("/courses");
        return z.array(CourseDtoSchema).parse(response).map(CourseMapper.toModel);
    },

    async getCourse(id: string): Promise<Course> {
        const { $api } = useNuxtApp();
        const response = await $api<CourseDto>(`/courses/${id}`);
        return CourseMapper.toModel(CourseDtoSchema.parse(response));
    },

    async createCourse(course: { code: string; name: string; credits: number }) {
        const { $api } = useNuxtApp();
        return await $api("/admin/courses", {
            method: "POST",
            body: course,
        });
    },

    async updateCourse(id: string, course: { code?: string; name?: string; credits?: number }): Promise<unknown> {
        const { $api } = useNuxtApp();
        return await $api(`/admin/courses/${id}`, {
            method: "PUT",
            body: course,
        });
    },

    async deleteCourse(id: string) {
        const { $api } = useNuxtApp();
        return await $api(`/admin/courses/${id}`, {
            method: "DELETE",
        });
    },
};
