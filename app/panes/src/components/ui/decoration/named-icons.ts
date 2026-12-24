import {
  GitBranchIcon,
  GitMergeIcon,
  GitPullRequestIcon,
  LockIcon,
  LockOpenIcon,
  StarIcon,
  WarningIcon,
  type Icon,
} from '@phosphor-icons/react'

export const NAMED_ICONS: Record<string, Icon> = {
  'git-branch': GitBranchIcon,
  'git-merge': GitMergeIcon,
  'git-pull-request': GitPullRequestIcon,
  lock: LockIcon,
  'lock-fill': LockIcon,
  'lock-open': LockOpenIcon,
  star: StarIcon,
  warning: WarningIcon,
}
