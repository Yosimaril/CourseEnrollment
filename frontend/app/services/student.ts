import { z } from "zod";
import { StudentDtoSchema, type StudentDto } from "~/dto/studentDto";
import { StudentMapper } from "~/mapper/studentMapper";
import type { Student, StudentCreate, StudentUpdate } from "~/models/student";

export const StudentService = {
    async getStudents(): Promise<Student[]> {
        const { $api } = useNuxtApp();
        const response = await $api<StudentDto[]>("/admin/students");
        return z.array(StudentDtoSchema).parse(response).map(StudentMapper.toModel);
    },

    async getStudent(id: number): Promise<Student> {
        const { $api } = useNuxtApp();
        const response = await $api<StudentDto>(`/admin/students/${id}`);
        return StudentMapper.toModel(StudentDtoSchema.parse(response));
    },

    async createStudent(student: StudentCreate): Promise<Student> {
        const { $api } = useNuxtApp();
        const response = await $api<StudentDto>("/admin/students", {
            method: "POST",
            body: student,
        });
        return StudentMapper.toModel(StudentDtoSchema.parse(response));
    },

    async updateStudent(id: number, student: StudentUpdate): Promise<Student> {
        const { $api } = useNuxtApp();
        const response = await $api<StudentDto>(`/admin/students/${id}`, {
            method: "PUT",
            body: student,
        });
        return StudentMapper.toModel(StudentDtoSchema.parse(response));
    },

    async deleteStudent(id: number): Promise<void> {
        const { $api } = useNuxtApp();
        await $api(`/admin/students/${id}`, {
            method: "DELETE",
        });
    },
};
