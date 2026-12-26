use std::path::Path;

use base64::Engine as _;
use base64::engine::general_purpose::STANDARD;
use daemonapi::Call;
use serde_json::{Value, json};
use sidebar::{IconChoice, IconTarget, ProjectId, SpaceIcon};

use crate::model::live::Files;
use crate::model::live::PlanError;
use crate::model::live::State;
use crate::model::sidebar::plan::Plan;

const ICON: &str = "icon";
const PNG: &str = "image/png";
const JPEG: &str = "image/jpeg";
const WEBP: &str = "image/webp";

fn mime_of(path: &str) -> Result<&'static str, PlanError> {
    let extension = Path::new(path)
        .extension()
        .and_then(std::ffi::OsStr::to_str)
        .map(str::to_ascii_lowercase);
    match extension.as_deref() {
        Some("png") => Ok(PNG),
        Some("jpg" | "jpeg") => Ok(JPEG),
        Some("webp") => Ok(WEBP),
        _ => Err(PlanError::IconType),
    }
}

fn upload(
    files: &dyn Files,
    base: &str,
    path: &str,
) -> Result<Call, PlanError> {
    let mime = mime_of(path)?;
    let bytes = files
        .read(Path::new(path))
        .map_err(PlanError::IconUnreadable)?;
    let name = Path::new(path)
        .file_name()
        .and_then(std::ffi::OsStr::to_str)
        .unwrap_or(ICON);
    Ok(Call::put(base.to_owned()).file(ICON, (name, mime), &bytes))
}

pub(crate) fn calls(
    files: &dyn Files,
    entity: &str,
    icon: &SpaceIcon,
) -> Result<Vec<Call>, PlanError> {
    let base = format!("{entity}/icon");
    let call = match icon {
        SpaceIcon::Default => Call::delete(base),
        SpaceIcon::Emoji(emoji) => Call::put(format!("{base}/emoji")).json(json!({"emoji": emoji})),
        SpaceIcon::Image(path) => upload(files, &base, path)?,
    };
    Ok(vec![call])
}

pub(crate) fn space_route(project: &str) -> String {
    daemonapi::Route::space(project).to_string()
}

pub(crate) fn space(
    (state, files): (&State, &dyn Files),
    project: &ProjectId,
    icon: &SpaceIcon,
) -> Result<Plan, PlanError> {
    let slot = crate::model::sidebar::reads::host_of(state, project.as_str())
        .ok_or(PlanError::SpaceNotLoaded)?;
    let calls = calls(files, &space_route(project.as_str()), icon)?;
    Ok(Plan::of(&slot.spec.id, calls).marking(IconTarget::Space(project.clone())))
}

pub(crate) fn values(
    files: &dyn Files,
    choice: &IconChoice,
) -> Result<Value, PlanError> {
    match choice {
        IconChoice::Source(id) => Ok(json!({"source": id})),
        IconChoice::Set(SpaceIcon::Default) => Ok(json!({ICON: ""})),
        IconChoice::Set(SpaceIcon::Emoji(emoji)) => Ok(json!({ICON: emoji})),
        IconChoice::Set(SpaceIcon::Image(path)) => {
            mime_of(path)?;
            let bytes = files
                .read(Path::new(path))
                .map_err(PlanError::IconUnreadable)?;
            Ok(json!({"image": STANDARD.encode(bytes)}))
        },
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::live::Follower;
    use sidebar::Command;

    use crate::test_support::FakeFiles;

    #[test]
    fn each_icon_kind_reaches_its_route_and_a_bad_image_is_refused_before_any_call() {
        let files = FakeFiles::default();
        let reset = calls(&files, &space_route("p"), &SpaceIcon::Default).unwrap();
        assert_eq!(
            (reset[0].method, reset[0].path.as_str()),
            ("DELETE", "/v1/spaces/p/icon")
        );
        let emoji = calls(&files, &space_route("p"), &SpaceIcon::Emoji("🦀".into())).unwrap();
        assert_eq!(emoji[0].path, "/v1/spaces/p/icon/emoji");
        assert_eq!(emoji[0].body, Some(json!({"emoji": "🦀"})));
        assert!(calls(&files, &space_route("p"), &SpaceIcon::Image("a.gif".into())).is_err());
        assert!(
            calls(
                &files,
                &space_route("p"),
                &SpaceIcon::Image("/gone.png".into())
            )
            .is_err()
        );
        files.put("/icons/mark.PNG", b"png");
        let image = calls(
            &files,
            &space_route("p"),
            &SpaceIcon::Image("/icons/mark.PNG".into()),
        )
        .unwrap();
        assert_eq!(
            (image[0].method, image[0].path.as_str()),
            ("PUT", "/v1/spaces/p/icon")
        );
        assert!(
            image[0]
                .headers
                .iter()
                .any(|(name, value)| name == "content-type"
                    && value.starts_with("multipart/form-data; boundary="))
        );
    }

    #[test]
    fn each_choice_becomes_the_value_its_owners_icon_action_takes() {
        let files = FakeFiles::default();
        files.put("/icons/mark.png", b"img");
        let cases = [
            (IconChoice::Set(SpaceIcon::Default), json!({ICON: ""})),
            (
                IconChoice::Set(SpaceIcon::Emoji("⭐".into())),
                json!({ICON: "⭐"}),
            ),
            (
                IconChoice::Set(SpaceIcon::Image("/icons/mark.png".into())),
                json!({"image": "aW1n"}),
            ),
            (
                IconChoice::Source("forge".into()),
                json!({"source": "forge"}),
            ),
        ];
        for (choice, want) in cases {
            assert_eq!(values(&files, &choice).ok(), Some(want), "{choice:?}");
        }
    }

    #[test]
    fn an_unreadable_or_unsupported_image_is_refused_before_any_call() {
        let files = FakeFiles::default();
        for path in ["/gone.png", "a.gif"] {
            let choice = IconChoice::Set(SpaceIcon::Image(path.into()));
            assert!(values(&files, &choice).is_err(), "{path}");
        }
    }

    #[test]
    fn a_space_icon_marks_its_space_busy_while_it_runs() {
        let (state, _) = crate::test_support::state();
        let files = FakeFiles::default();
        let command = Command::SetSpaceIcon {
            project: ProjectId::from("p"),
            icon: SpaceIcon::Default,
        };
        let plan = crate::model::sidebar::plan::execution::planner::plan(
            (&state, &files),
            Follower::MAIN,
            &command,
        )
        .ok();
        let marked = plan.and_then(|plan| plan.marking);
        assert_eq!(marked, Some(IconTarget::Space(ProjectId::from("p"))));
    }
}
