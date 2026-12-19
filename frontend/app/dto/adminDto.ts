import { z } from "zod";
import { BaseIdDto } from "./baseIdDto";
import { BaseTimestampDto } from "./baseTimestampDto";

export const AdminDtoSchema = BaseIdDto.merge(BaseTimestampDto).extend({
    ulid: z.string(),
    username: z.string(),
    email: z.email(),
});

export type AdminDto = z.infer<typeof AdminDtoSchema>;
