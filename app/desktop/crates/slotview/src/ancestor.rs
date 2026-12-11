use std::collections::{HashMap, HashSet};

use crate::Badge;
use crate::badges::{is_ignored, is_marked};

#[derive(Clone, Debug, Default)]
pub struct Ancestor {
    badges: HashMap<String, Vec<Badge>>,
    beneath: HashSet<String>,
}

impl Ancestor {
    pub fn new(entries: impl IntoIterator<Item = (String, Vec<Badge>)>) -> Self {
        let badges: HashMap<String, Vec<Badge>> = entries
            .into_iter()
            .map(|(path, badges)| (path.trim_end_matches('/').to_owned(), badges))
            .collect();
        let beneath = badges
            .iter()
            .filter(|(_, badges)| badges.iter().any(is_marked))
            .flat_map(|(path, _)| ancestors(path))
            .map(str::to_owned)
            .collect();
        Self { badges, beneath }
    }

    pub fn resolve(
        &self,
        path: &str,
    ) -> &[Badge] {
        if let Some(own) = self.badges.get(path) {
            return own;
        }
        let nearest_first: Vec<&str> = ancestors(path).rev().collect();
        let ignored = nearest_first
            .iter()
            .find_map(|parent| self.badges_where(parent, is_ignored));
        let whole = nearest_first
            .iter()
            .filter(|parent| !self.beneath.contains(**parent))
            .find_map(|parent| self.badges_where(parent, is_marked));
        ignored.or(whole).unwrap_or_default()
    }

    fn badges_where(
        &self,
        path: &str,
        keep: fn(&Badge) -> bool,
    ) -> Option<&[Badge]> {
        let badges = self.badges.get(path)?;
        badges.iter().any(keep).then_some(badges.as_slice())
    }
}

fn ancestors(path: &str) -> impl DoubleEndedIterator<Item = &str> {
    path.match_indices('/')
        .filter_map(|(at, _)| path.get(..at))
        .collect::<Vec<_>>()
        .into_iter()
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::Tone;

    fn badge(
        text: Option<&str>,
        tone: Tone,
    ) -> Badge {
        Badge {
            icon: None,
            text: text.map(str::to_owned),
            tone,
            tooltip: None,
            lead: false,
            compact: false,
        }
    }

    fn marked(text: &str) -> Vec<Badge> {
        vec![badge(Some(text), Tone::Warning)]
    }

    fn ignored() -> Vec<Badge> {
        vec![badge(None, Tone::Muted)]
    }

    fn ancestor(table: &[(&str, Vec<Badge>)]) -> Ancestor {
        Ancestor::new(
            table
                .iter()
                .map(|(path, badges)| ((*path).to_owned(), badges.clone())),
        )
    }

    type Case = (
        &'static str,
        Vec<(&'static str, Vec<Badge>)>,
        &'static str,
        Vec<Badge>,
    );

    fn check(cases: &[Case]) {
        for (name, table, path, expected) in cases {
            assert_eq!(ancestor(table).resolve(path), expected.as_slice(), "{name}");
        }
    }

    #[test]
    fn a_row_draws_its_own_badges_or_the_ones_it_inherits() {
        let cases = [
            (
                "own badges win over any ancestor",
                vec![("build", ignored()), ("build/a.rs", marked("M"))],
                "build/a.rs",
                marked("M"),
            ),
            (
                "inside an ignored directory",
                vec![("build", ignored())],
                "build/out/a.o",
                ignored(),
            ),
            (
                "ignored ancestor beats a reported-whole one",
                vec![("src", marked("U")), ("src/gen", ignored())],
                "src/gen/a.rs",
                ignored(),
            ),
        ];
        check(&cases);
    }

    #[test]
    fn a_directory_reported_whole_is_drawn_on_what_is_beneath_it() {
        let cases = [
            (
                "directory reported whole",
                vec![("docs", marked("U"))],
                "docs/guide/a.md",
                marked("U"),
            ),
            (
                "nearest whole ancestor",
                vec![("docs", marked("U")), ("docs/guide", marked("A"))],
                "docs/guide/a.md",
                marked("A"),
            ),
            (
                "a roll-up with a badged child beneath is never inherited",
                vec![("src", marked("M")), ("src/main.rs", marked("M"))],
                "src/other.rs",
                vec![],
            ),
            (
                "text-less muted beneath does not stop the whole directory",
                vec![("docs", marked("U")), ("docs/tmp", ignored())],
                "docs/a.md",
                marked("U"),
            ),
            (
                "trailing slash keys name the directory",
                vec![("docs/", marked("U"))],
                "docs/a.md",
                marked("U"),
            ),
        ];
        check(&cases);
    }

    #[test]
    fn rows_with_nothing_to_inherit_draw_nothing() {
        let cases = [
            (
                "no ancestor badge",
                vec![("other", marked("U"))],
                "docs/a.md",
                vec![],
            ),
            (
                "a sibling is not an ancestor",
                vec![("docs", marked("U"))],
                "docs2/a.md",
                vec![],
            ),
            (
                "top level file",
                vec![("docs", marked("U"))],
                "a.md",
                vec![],
            ),
        ];
        check(&cases);
    }
}
