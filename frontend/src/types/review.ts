import type { Book } from './book'
import type { User } from './auth'

export interface BookReview {
  id: string
  user_id: string
  book_id: string
  rating: number // 0 a 10 com step 0.5
  comment: string
  has_spoiler?: boolean
  created_at: string
  updated_at: string
  user?: User
  book?: Book
}

export interface CreateReviewPayload {
  rating: number
  comment?: string
  has_spoiler?: boolean
}

export interface UpdateReviewPayload {
  rating?: number
  comment?: string
  has_spoiler?: boolean
}

export interface BookReviewsResponse {
  reviews: BookReview[]
  count: number
  average: number
}
