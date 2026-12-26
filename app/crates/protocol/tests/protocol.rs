use protocol::{
    CommandId, DisplayText, DocumentPath, EventName, ExtensionId, ExtensionStatus, ExternalUrl,
    KeyBinding, KeyChord, Lifecycle, MethodName, OpenMode, PaneFrame, PaneId, PaneOpen, PaneState,
    PaneTitle, PaneTypeId, Params, RequestId, SDK_VERSION, SETTINGS_FRAME_VERSION, SdkVersion,
    SettingKey, SettingValues, ShellFrame, SpaceId, StatusKind, ThemeTokens, decode_pane_frame,
    decode_shell_frame, encode,
};
use serde_json::json;

fn assert_pane_frames_round_trip(frames: &[PaneFrame]) -> protocol::Result<()> {
    for frame in frames {
        let text = encode(frame)?;
        assert_eq!(&decode_pane_frame(&text)?, frame, "{text}");
    }
    Ok(())
}

fn assert_shell_frames_round_trip(frames: &[ShellFrame]) -> protocol::Result<()> {
    for frame in frames {
        let text = encode(frame)?;
        assert_eq!(&decode_shell_frame(&text)?, frame, "{text}");
    }
    Ok(())
}

#[test]
fn every_pane_frame_round_trips() {
    let type_id = PaneTypeId::new("ext.git.review").unwrap();
    let cases = [
        PaneFrame::Register {
            type_id: type_id.clone(),
            sdk: SDK_VERSION,
        },
        PaneFrame::Open(PaneOpen {
            type_id,
            params: Params::default().with("threadId", "t").unwrap(),
            file: Some(DocumentPath::new("src/a.ts").unwrap()),
            url: None,
            mode: OpenMode::Preview,
        }),
        PaneFrame::SetTitle {
            title: PaneTitle::new("x").unwrap(),
        },
        PaneFrame::SetState {
            state: PaneState::new(json!({"a": [1, 2]})).unwrap(),
        },
        PaneFrame::Request {
            id: RequestId::new(3),
            method: MethodName::new("review.diff").unwrap(),
            params: json!({"a": 1}),
        },
        PaneFrame::Subscribe {
            id: RequestId::new(4),
            event: EventName::new("review.updated").unwrap(),
        },
        PaneFrame::Unsubscribe {
            id: RequestId::new(4),
        },
        PaneFrame::RunCommand {
            command: CommandId::new("ext.git.openReview").unwrap(),
        },
        PaneFrame::SetDirty { dirty: true },
    ];
    assert_pane_frames_round_trip(&cases).unwrap();
}

#[test]
fn the_settings_set_frame_round_trips() {
    let cases = [PaneFrame::SettingsSet {
        version: SETTINGS_FRAME_VERSION,
        key: SettingKey::new("showMinimap").unwrap(),
        value: json!(true),
    }];
    assert_pane_frames_round_trip(&cases).unwrap();
}

#[test]
fn every_shell_frame_round_trips() {
    let ext = ExtensionId::new("git").unwrap();
    let cases = [
        ShellFrame::Lifecycle {
            pane_id: PaneId::new("p1").unwrap(),
            event: Lifecycle::Mount,
            params: Params::default().with("spaceId", "s").unwrap(),
            state: PaneState::default(),
        },
        ShellFrame::ExtensionEvent {
            extension_id: ext.clone(),
            space_id: Some(SpaceId::new("s1").unwrap()),
            name: EventName::new("review.updated").unwrap(),
            payload: json!({"n": 1}),
        },
        ShellFrame::Save,
        ShellFrame::ExtensionStatus(ExtensionStatus::new(
            ext,
            StatusKind::Unavailable,
            Some(DisplayText::new("crashed").unwrap()),
        )),
        ShellFrame::Keybindings {
            bindings: vec![KeyBinding::new(
                KeyChord::new("mod+k").unwrap(),
                CommandId::new("palette.open").unwrap(),
            )],
        },
        ShellFrame::ProtocolError {
            message: DisplayText::new("frame too large").unwrap(),
        },
        ShellFrame::Theme {
            tokens: ThemeTokens::default().with("color-bg", "#111").unwrap(),
        },
    ];
    assert_shell_frames_round_trip(&cases).unwrap();
}

#[test]
fn wire_shapes_are_camel_case_with_dotted_kinds() {
    let status = ShellFrame::ExtensionStatus(ExtensionStatus::new(
        ExtensionId::new("git").unwrap(),
        StatusKind::Back,
        None,
    ));
    let park = ShellFrame::Lifecycle {
        pane_id: PaneId::new("p1").unwrap(),
        event: Lifecycle::Park,
        params: Params::default(),
        state: PaneState::default(),
    };
    let register = PaneFrame::Register {
        type_id: PaneTypeId::new("core.chat").unwrap(),
        sdk: SdkVersion::new(1, 0),
    };
    let cases = [
        (
            encode(&status),
            r#"{"sdk":1,"kind":"extension.status","extensionId":"git","status":"back"}"#,
        ),
        (
            encode(&park),
            r#"{"sdk":1,"kind":"lifecycle","paneId":"p1","event":"park","params":{},"state":null}"#,
        ),
        (
            encode(&register),
            r#"{"sdk":1,"kind":"pane.register","typeId":"core.chat","sdkVersion":"1.0"}"#,
        ),
    ];
    for (encoded, expected) in cases {
        assert_eq!(encoded.unwrap(), expected, "{expected}");
    }
}

#[test]
fn the_settings_frame_is_versioned_and_carries_the_whole_set() {
    let frame = ShellFrame::Settings {
        version: SETTINGS_FRAME_VERSION,
        values: SettingValues::default().with("tabSize", json!(4)).unwrap(),
    };
    let text = encode(&frame).unwrap();
    assert_eq!(
        text, r#"{"sdk":1,"kind":"settings","version":1,"values":{"tabSize":4}}"#,
        "shape"
    );
    assert_eq!(decode_shell_frame(&text).unwrap(), frame, "round trip");
}

#[test]
fn unbounded_or_malformed_strings_in_pane_frames_are_rejected() {
    let long = "x".repeat(300);
    for text in [
        format!(r#"{{"sdk":1,"kind":"pane.setTitle","title":"{long}"}}"#),
        r#"{"sdk":1,"kind":"pane.setTitle","title":"a\nb"}"#.to_owned(),
        r#"{"sdk":1,"kind":"request","id":1,"method":"a b","params":null}"#.to_owned(),
        r#"{"sdk":1,"kind":"subscribe","id":1,"event":""}"#.to_owned(),
        r#"{"sdk":1,"kind":"command.run","command":"x/y"}"#.to_owned(),
        r#"{"sdk":1,"kind":"pane.open","typeId":"ext.my_ext.x","params":{}}"#.to_owned(),
        r#"{"sdk":1,"kind":"pane.open","typeId":"core.chat","params":{"k":"a b"}}"#.to_owned(),
        format!(
            r#"{{"sdk":1,"kind":"pane.setState","state":"{}"}}"#,
            "x".repeat(64 * 1024)
        ),
    ] {
        assert!(decode_pane_frame(&text).is_err(), "{text}");
    }
}

#[test]
fn a_pane_cannot_claim_an_identity() {
    let text = r#"{"sdk":1,"kind":"pane.setTitle","title":"t","paneId":"other"}"#;
    assert_eq!(
        decode_pane_frame(text).unwrap(),
        PaneFrame::SetTitle {
            title: PaneTitle::new("t").unwrap()
        },
        "the claimed id is ignored"
    );
}

#[test]
fn a_pane_open_names_the_page_a_browser_opens_at() {
    let text = r#"{"sdk":1,"kind":"pane.open","typeId":"core.browser","params":{},"url":"https://example.com/docs"}"#;
    let expected = PaneFrame::Open(PaneOpen {
        type_id: PaneTypeId::new("core.browser").unwrap(),
        params: Params::default(),
        file: None,
        url: Some(ExternalUrl::new("https://example.com/docs").unwrap()),
        mode: OpenMode::Kept,
    });
    assert_eq!(decode_pane_frame(text).unwrap(), expected);
    let script = text.replace("https://example.com/docs", "javascript:alert(1)");
    assert!(
        decode_pane_frame(&script).is_err(),
        "no script runs as a page"
    );
}

fn editor_open(
    file: Option<&str>,
    mode: OpenMode,
) -> protocol::Result<PaneFrame> {
    Ok(PaneFrame::Open(PaneOpen {
        type_id: PaneTypeId::new("core.editor")?,
        params: Params::default(),
        file: file.map(DocumentPath::new).transpose()?,
        url: None,
        mode,
    }))
}

#[test]
fn a_pane_open_names_a_document_and_whether_it_previews_and_old_pages_still_open_tabs() {
    let old = r#"{"sdk":1,"kind":"pane.open","typeId":"core.editor","params":{}}"#;
    let new = r#"{"sdk":1,"kind":"pane.open","typeId":"core.editor","params":{},"file":"src/a.ts","mode":"preview"}"#;
    let cases = [
        (old, editor_open(None, OpenMode::Kept).unwrap()),
        (
            new,
            editor_open(Some("src/a.ts"), OpenMode::Preview).unwrap(),
        ),
    ];
    for (text, expected) in cases {
        assert_eq!(decode_pane_frame(text).unwrap(), expected, "{text}");
    }
    let climbing =
        r#"{"sdk":1,"kind":"pane.open","typeId":"core.editor","params":{},"file":"../x"}"#;
    assert!(
        decode_pane_frame(climbing).is_err(),
        "no way out of the workspace"
    );
}

#[test]
fn modal_panel_and_slot_frames_decode_from_their_wire_text() {
    let pane = [
        r#"{"sdk":1,"kind":"modal.close","result":{"value":{"ok":1},"resume-consent":"keep-work-at-risk"}}"#,
        r#"{"sdk":1,"kind":"modal.dismissAnswer","close":true}"#,
        r#"{"sdk":1,"kind":"slot.action","extensionId":"git","action":"git.retry","params":{}}"#,
    ];
    for text in pane {
        let frame = decode_pane_frame(text).unwrap();
        assert_eq!(encode(&frame).unwrap(), text);
    }
    let shell = [
        r#"{"sdk":1,"kind":"modal.dismissRequest"}"#,
        r#"{"sdk":1,"kind":"panel.context","threadId":"t1"}"#,
        r#"{"sdk":1,"kind":"slot.thread.notices","items":[{"extensionId":"git","text":"Moved","tone":"muted"}]}"#,
    ];
    for text in shell {
        let frame = decode_shell_frame(text).unwrap();
        assert_eq!(encode(&frame).unwrap(), text);
    }
}

#[test]
fn a_slot_frame_drops_the_items_it_cannot_read_and_a_new_frame_kind_is_refused() {
    let text = r#"{"sdk":1,"kind":"slot.thread-header.chips","items":[{"extensionId":"git","segments":[{"text":"+1","tone":"positive"}]},{"extensionId":"git","segments":[{"text":"x","tone":"sparkly"}]}]}"#;
    let ShellFrame::ThreadHeaderChips { items } = decode_shell_frame(text).unwrap() else {
        panic!("not a chips frame");
    };
    assert_eq!(items.0.len(), 1, "the unknown tone is skipped");
    let future = r#"{"sdk":1,"kind":"slot.from-the-future","items":[]}"#;
    assert!(decode_shell_frame(future).is_err(), "readers drop it");
}
