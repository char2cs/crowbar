const PROJECTS: &str = "/v0/projects";
const HOME: &str = "home";
const REPOS: &str = "repos";

pub(crate) fn repos(project: &str) -> String {
    format!("{PROJECTS}/{project}/{REPOS}")
}

pub(crate) fn of(
    project: &str,
    repo: &str,
) -> String {
    if repo.is_empty() {
        return format!("{PROJECTS}/{project}/{HOME}");
    }
    format!("{PROJECTS}/{project}/{REPOS}/{repo}")
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_repo_scope_nests_under_its_project_and_home_has_its_own_mount() {
        assert_eq!(of("p", "r"), "/v0/projects/p/repos/r");
        assert_eq!(of("p", ""), "/v0/projects/p/home");
        assert_eq!(repos("p"), "/v0/projects/p/repos");
    }
}
