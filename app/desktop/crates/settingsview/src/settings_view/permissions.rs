mod permissions_requested;

use gpui::{Context, Window};
use settings::{Effect, PermissionSheet};

use crate::interaction::OpenedPermissions;
use crate::settings_view::SettingsView;
use crate::settings_view::permissions::permissions_requested::PermissionsRequested;

impl SettingsView {
    pub(super) fn open_permissions(
        &mut self,
        effect: Option<Effect>,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> Option<Effect> {
        let asked = effect.as_ref().and_then(PermissionsRequested::of);
        let Some(PermissionsRequested(extension)) = asked else {
            return effect;
        };
        self.permissions = Some(OpenedPermissions {
            extension,
            host: self.host(),
            back: window.focused(cx),
        });
        None
    }

    pub(super) fn close_permissions(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<Effect> {
        let back = self.permissions.take()?.back?;
        window.focus(&back, cx);
        None
    }

    pub(super) fn permissions_shown(&self) -> Option<(&str, PermissionSheet)> {
        let opened = self.permissions.as_ref()?;
        let extension = opened.extension.as_str();
        let here = self.state.page()?.id().extension() == Some(extension);
        let same_host = opened.host == self.host();
        let sheet = self.records.permissions(extension)?;
        (here && same_host).then_some((extension, sheet))
    }

    pub(super) fn settle(&mut self) {
        if self.permissions_shown().is_none() {
            self.permissions = None;
        }
        self.sync_webview();
    }

    fn host(&self) -> Option<String> {
        self.state.engine_host().map(|host| host.id.clone())
    }
}

#[cfg(test)]
mod tests {
    use gpui::{Focusable as _, Modifiers, TestAppContext, VisualTestContext, point, px, size};
    use settings::{
        Change, EXTENSION_RECORDS, ExtensionSection, Line, PageId, PermissionSheet, Record,
        RecordAction, RecordCommand, RecordFlag, Tone,
    };

    use crate::interaction::Intent;
    use crate::screen::pages::records::test_support::{extension_backend, open_backed};
    use crate::test_support::{Harness, run};

    fn permission(
        id: &str,
        approved: Option<&str>,
    ) -> Record {
        match approved {
            Some(_) => Record::new(id, id).action(RecordAction::text("revoke", "Revoke")),
            None => Record::new(id, id)
                .line(Line::plain("Needs approval").toned(Tone::Warning))
                .action(RecordAction::text("approve", "Approve")),
        }
    }

    fn sheet(permissions: Vec<Record>) -> PermissionSheet {
        PermissionSheet {
            name: "Workflows".to_owned(),
            note: Some("Approved Dec 1, 2026.".to_owned()),
            permissions,
        }
    }

    fn many() -> Vec<Record> {
        let numbers = 0..40;
        numbers
            .map(|at| permission(&format!("p{at}"), Some("")))
            .collect()
    }

    fn page_of_workflows(
        cx: &mut TestAppContext,
        permissions: Vec<Record>,
    ) -> (Harness, &mut VisualTestContext) {
        let approval = ExtensionSection::Approval.source("dw");
        let on = Record::new("dw", "Workflows").flag(RecordFlag::new("enabled", "On").on());
        let summary = Record::new("dw", "All 1 approved")
            .action(RecordAction::text("permissions", "Manage…"));
        let lists = vec![
            (EXTENSION_RECORDS, vec![on]),
            (approval.as_str(), vec![summary]),
        ];
        let backend = extension_backend(lists).with_permissions("dw", sheet(permissions));
        open_backed(cx, "extension-dw", (backend, None))
    }

    fn manage(cx: &mut VisualTestContext) {
        let button = cx.debug_bounds("record-action-dw-permissions").unwrap();
        cx.simulate_click(button.center(), Modifiers::none());
        cx.run_until_parked();
    }

    fn shown(cx: &mut VisualTestContext) -> bool {
        cx.run_until_parked();
        cx.debug_bounds("permissions-list").is_some()
    }

    fn opened(cx: &mut TestAppContext) -> (Harness, &mut VisualTestContext) {
        let (harness, cx) = page_of_workflows(cx, vec![permission("mcp", Some(""))]);
        assert!(!shown(cx), "closed until asked for");
        manage(cx);
        assert!(shown(cx), "opened by its button");
        (harness, cx)
    }

    type Close = fn(&Harness, &mut VisualTestContext);

    fn escape(
        _: &Harness,
        cx: &mut VisualTestContext,
    ) {
        cx.simulate_keystrokes("escape");
    }

    fn scrim(
        _: &Harness,
        cx: &mut VisualTestContext,
    ) {
        cx.simulate_click(point(px(2.0), px(2.0)), Modifiers::none());
    }

    fn done(
        _: &Harness,
        cx: &mut VisualTestContext,
    ) {
        let button = cx.debug_bounds("permissions-done").unwrap();
        cx.simulate_click(button.center(), Modifiers::none());
    }

    fn uninstalled(
        harness: &Harness,
        _: &mut VisualTestContext,
    ) {
        harness.backend.uninstall("dw");
    }

    fn other_host(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) {
        run(harness, Intent::ChooseEngineHost("local".to_owned()), cx);
    }

    fn other_page(
        harness: &Harness,
        cx: &mut VisualTestContext,
    ) {
        harness
            .view
            .update(cx, |view, cx| view.show_page(&PageId::from("general"), cx));
    }

    const CLOSES: [(&str, Close); 6] = [
        ("escape", escape),
        ("the scrim", scrim),
        ("done", done),
        ("the extension is gone", uninstalled),
        ("another host", other_host),
        ("another page", other_page),
    ];

    #[gpui::test]
    fn each_way_out_closes_it_and_uncovers_the_webviews(cx: &mut TestAppContext) {
        for (name, close) in CLOSES {
            let (harness, cx) = opened(cx);
            assert!(ui::testing::covered(cx).0, "{name}: webviews are covered");
            close(&harness, cx);
            assert!(!shown(cx), "{name}");
            assert!(!ui::testing::covered(cx).0, "{name}: webviews are back");
        }
    }

    #[gpui::test]
    fn it_does_not_come_back_with_its_page_or_its_host(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx);
        other_host(&harness, cx);
        run(&harness, Intent::ChooseEngineHost("box".to_owned()), cx);
        assert!(!shown(cx), "the same host again");
        manage(cx);
        other_page(&harness, cx);
        run(&harness, Intent::Select("extension-dw".into()), cx);
        assert!(!shown(cx), "the same page again");
    }

    #[gpui::test]
    fn a_change_elsewhere_redraws_it_while_it_stays_open(cx: &mut TestAppContext) {
        let (harness, cx) = opened(cx);
        let source = ExtensionSection::Permissions.source("dw");
        let revoke = cx.debug_bounds("record-action-mcp-revoke").unwrap();
        cx.simulate_click(revoke.center(), Modifiers::none());
        let command = RecordCommand::Run {
            action: "revoke".to_owned(),
        };
        let sent = (source, "mcp".to_owned(), command);
        assert_eq!(harness.backend.commands(), [sent]);
        let missing = sheet(vec![permission("mcp", None)]);
        let backend = harness.backend.clone().with_permissions("dw", missing);
        backend.notify(&Change::Records(EXTENSION_RECORDS.to_owned()));
        assert!(shown(cx), "still open");
        assert!(cx.debug_bounds("record-action-mcp-approve").is_some());
        assert!(cx.debug_bounds("record-action-mcp-revoke").is_none());
    }

    #[gpui::test]
    fn a_long_list_scrolls_between_the_title_and_done(cx: &mut TestAppContext) {
        let (_harness, cx) = page_of_workflows(cx, many());
        manage(cx);
        cx.simulate_resize(size(px(900.0), px(600.0)));
        cx.run_until_parked();
        let list = cx.debug_bounds("permissions-list").unwrap();
        let done = cx.debug_bounds("permissions-done").unwrap();
        assert!(list.bottom() <= done.top(), "{list:?} {done:?}");
        assert!(done.bottom() <= px(600.0), "{done:?}");
        let first = "record-extension-permissions:dw-p0";
        let before = cx.debug_bounds(first).unwrap().top();
        cx.simulate_event(gpui::ScrollEvent {
            position: list.center(),
            delta: gpui::ScrollDelta::Pixels(point(px(0.0), px(-300.0))),
            ..Default::default()
        });
        cx.run_until_parked();
        let after = cx.debug_bounds(first).unwrap().top();
        assert_eq!(before - after, px(300.0));
    }

    #[gpui::test]
    fn closing_it_hands_the_keyboard_back_to_what_held_it(cx: &mut TestAppContext) {
        let (harness, cx) = page_of_workflows(cx, vec![permission("mcp", None)]);
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        manage(cx);
        cx.simulate_keystrokes("escape");
        cx.run_until_parked();
        let held = harness.view.update_in(cx, |view, window, cx| {
            view.search.focus_handle(cx).is_focused(window)
        });
        assert!(held, "the search field has it again");
    }
}
