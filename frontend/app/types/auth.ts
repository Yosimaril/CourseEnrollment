import type { UserRoleEnum } from "~/constants/userRoleEnum";

export interface AuthUser {
    id: number;
    ulid?: string;
    username: string;
    email: string;
    role: UserRoleEnum;
    nrp?: string;
    max_credits?: number;
    created_at?: string;
    updated_at?: string;
}

export interface LoginRequest {
    email: string;
    password: string;
}

export interface LoginResponse {
    message: string;
    token: string;
    user?: AuthUser;
}

export interface RegisterRequest {
    username: string;
    email: string;
    password: string;
    role: UserRoleEnum;
    nrp?: string;
    max_credits?: number;
}

export interface RegisterResponse {
    message: string;
    token: string;
    user: AuthUser;
}
