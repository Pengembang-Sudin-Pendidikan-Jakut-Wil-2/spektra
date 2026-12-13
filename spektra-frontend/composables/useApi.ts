/**
 * SPEKTRA - API Composable
 * Composable untuk HTTP requests
 */

import type { UseFetchOptions } from 'nuxt/app'
import type { ApiResponse } from '~/types'

export function useApi() {
  const config = useRuntimeConfig()
  const baseURL = config.public.apiBase

  /**
   * Generic fetch wrapper with error handling
   */
  async function apiFetch<T>(
    endpoint: string,
    options: UseFetchOptions<T> = {}
  ) {
    const { data, error, pending, refresh } = await useFetch<ApiResponse<T>>(
      endpoint,
      {
        baseURL,
        ...options,
        // Auto-attach auth token if available
        onRequest({ options }) {
          const token = useCookie('auth_token').value
          if (token) {
            options.headers = {
              ...options.headers,
              Authorization: `Bearer ${token}`
            }
          }
        },
        // Handle response errors
        onResponseError({ response }) {
          console.error('API Error:', response._data)
        }
      }
    )

    return {
      data,
      error,
      pending,
      refresh
    }
  }

  /**
   * GET request
   */
  async function get<T>(endpoint: string, options: UseFetchOptions<T> = {}) {
    return apiFetch<T>(endpoint, {
      ...options,
      method: 'GET'
    })
  }

  /**
   * POST request
   */
  async function post<T>(
    endpoint: string,
    body?: any,
    options: UseFetchOptions<T> = {}
  ) {
    return apiFetch<T>(endpoint, {
      ...options,
      method: 'POST',
      body
    })
  }

  /**
   * PUT request
   */
  async function put<T>(
    endpoint: string,
    body?: any,
    options: UseFetchOptions<T> = {}
  ) {
    return apiFetch<T>(endpoint, {
      ...options,
      method: 'PUT',
      body
    })
  }

  /**
   * PATCH request
   */
  async function patch<T>(
    endpoint: string,
    body?: any,
    options: UseFetchOptions<T> = {}
  ) {
    return apiFetch<T>(endpoint, {
      ...options,
      method: 'PATCH',
      body
    })
  }

  /**
   * DELETE request
   */
  async function del<T>(endpoint: string, options: UseFetchOptions<T> = {}) {
    return apiFetch<T>(endpoint, {
      ...options,
      method: 'DELETE'
    })
  }

  return {
    get,
    post,
    put,
    patch,
    delete: del
  }
}
