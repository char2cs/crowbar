use sidebar::Activity;

use crate::extensions::declaration::modal::modal_decl::ModalDecl;
use crate::extensions::declaration::modal::modal_params_refused::ModalParamsRefused;
use crate::extensions::invocation::actions::request::action_target::ActionTarget;

type Pair = (String, String);

pub type ModalParams = Vec<Pair>;

const MAX_PAIRS: usize = 8;
const MAX_BYTES: usize = 256;
const WORKING: &str = "true";

pub(crate) fn resolve(
    decl: &ModalDecl,
    asked: (&ActionTarget, Activity),
) -> Result<ModalParams, ModalParamsRefused> {
    if decl.params.len() > MAX_PAIRS {
        return Err(ModalParamsRefused::TooMany);
    }
    let named = decl
        .params
        .iter()
        .map(|name| pair(name, asked))
        .collect::<Result<Vec<_>, _>>()?;
    Ok(named.into_iter().flatten().collect())
}

fn pair(
    name: &str,
    (target, activity): (&ActionTarget, Activity),
) -> Result<Option<Pair>, ModalParamsRefused> {
    let value = match name {
        "folder" => target.folder.as_deref(),
        "thread" => target.thread.as_deref(),
        "space" => target.space.as_deref(),
        "working" => (activity == Activity::Working).then_some(WORKING),
        other => return Err(ModalParamsRefused::Unknown(other.to_owned())),
    };
    let Some(value) = value else {
        return Ok(None);
    };
    if value.len() > MAX_BYTES {
        return Err(ModalParamsRefused::TooLong);
    }
    Ok(Some((name.to_owned(), value.to_owned())))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn decl(params: &[&str]) -> ModalDecl {
        ModalDecl {
            id: "discard".into(),
            title: String::new(),
            entry: String::new(),
            size: String::new(),
            params: params.iter().map(|name| (*name).to_owned()).collect(),
        }
    }

    fn target() -> ActionTarget {
        ActionTarget {
            space: Some("p".into()),
            folder: Some("f".into()),
            thread: None,
        }
    }

    #[test]
    fn only_the_declared_ids_the_row_has_are_passed() {
        let cases = [
            (vec![], vec![]),
            (vec!["folder"], vec![("folder", "f")]),
            (
                vec!["space", "folder", "thread"],
                vec![("space", "p"), ("folder", "f")],
            ),
        ];
        for (names, expected) in cases {
            let expected: Vec<(String, String)> = expected
                .into_iter()
                .map(|(key, id)| (key.to_owned(), id.to_owned()))
                .collect();
            assert_eq!(
                resolve(&decl(&names), (&target(), Activity::Idle)),
                Ok(expected),
                "{names:?}"
            );
        }
    }

    #[test]
    fn a_dialog_is_told_that_the_thread_is_working_only_while_it_is() {
        let working = ("working".to_owned(), "true".to_owned());
        let cases = [
            (Activity::Working, vec![working]),
            (Activity::Idle, Vec::new()),
        ];
        for (activity, expected) in cases {
            let passed = resolve(&decl(&["working"]), (&target(), activity));
            assert_eq!(passed, Ok(expected), "{activity:?}");
        }
    }

    #[test]
    fn a_modal_over_eight_pairs_a_long_id_or_an_unknown_name_is_refused() {
        let nine = vec!["folder"; 9];
        let long = ActionTarget {
            folder: Some("x".repeat(257)),
            ..ActionTarget::default()
        };
        assert_eq!(
            resolve(&decl(&nine), (&target(), Activity::Idle)),
            Err(ModalParamsRefused::TooMany)
        );
        assert_eq!(
            resolve(&decl(&["folder"]), (&long, Activity::Idle)),
            Err(ModalParamsRefused::TooLong)
        );
        assert_eq!(
            resolve(&decl(&["branch"]), (&target(), Activity::Idle)),
            Err(ModalParamsRefused::Unknown("branch".into()))
        );
    }

    #[test]
    fn eight_pairs_of_the_largest_size_are_allowed() {
        let eight = vec!["folder"; 8];
        let largest = ActionTarget {
            folder: Some("x".repeat(256)),
            ..ActionTarget::default()
        };
        assert_eq!(
            resolve(&decl(&eight), (&largest, Activity::Idle)).map(|pairs| pairs.len()),
            Ok(8)
        );
    }
}
