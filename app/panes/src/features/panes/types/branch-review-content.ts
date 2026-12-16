import type { BranchReviewView } from './branch-review-view'
import type { EditorTabBase } from './editor-tab-base'

export interface BranchReviewContent extends EditorTabBase {
  type: 'branchReview'
  wsId: string
  view?: BranchReviewView
}
