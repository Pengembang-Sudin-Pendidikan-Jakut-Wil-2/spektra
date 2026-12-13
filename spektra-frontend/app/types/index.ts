/**
 * SPEKTRA - Type Definitions
 * Definisi tipe TypeScript untuk aplikasi
 */

// Base types
export interface BaseEntity {
  id: string | number
  createdAt?: string
  updatedAt?: string
}

// User & Authentication
export interface User extends BaseEntity {
  username: string
  email: string
  fullName: string
  role: UserRole
  avatar?: string
  isActive: boolean
}

export enum UserRole {
  ADMIN = 'admin',
  PEMBINA = 'pembina',
  SISWA = 'siswa',
  KEPALA_SEKOLAH = 'kepala_sekolah'
}

// API Response
export interface ApiResponse<T = any> {
  success: boolean
  message?: string
  data?: T
  errors?: Record<string, string[]>
}

export interface PaginatedResponse<T = any> {
  data: T[]
  meta: {
    currentPage: number
    lastPage: number
    perPage: number
    total: number
  }
}

// Form & Validation
export interface FormErrors {
  [key: string]: string | string[]
}

export interface ValidationRule {
  required?: boolean
  minLength?: number
  maxLength?: number
  pattern?: RegExp
  custom?: (value: any) => boolean | string
}

// Generic utility types
export type Nullable<T> = T | null
export type Optional<T> = T | undefined
export type AsyncData<T> = {
  data: T | null
  loading: boolean
  error: Error | null
}
