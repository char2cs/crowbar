use gpui::{Context, Pixels, Point, Window};
use sidebar::{Command, DockSide, Intent, ProjectId, Visibility};

use crate::chrome::{Check, MenuEntry};
use crate::sidebar::Sidebar;

pub(crate) fn sidebar_menu(
    space: Option<(&ProjectId, Vec<MenuEntry>)>,
    side: DockSide,
    reopen: MenuEntry,
) -> Vec<MenuEntry> {
    let creating = space.map(of_the_space).into_iter().flatten();
    let rest = [
        sends("Edit Theme…", Command::EditTheme),
        sends("Settings…", Command::OpenSettings),
        MenuEntry::Separator,
        reopen,
        MenuEntry::Separator,
        side_toggle(side),
    ];
    [hide_entry(), MenuEntry::Separator]
        .into_iter()
        .chain(creating)
        .chain(rest)
        .collect()
}

const REOPEN: &str = "Reopen Closed Tab";

fn hide_entry() -> MenuEntry {
    MenuEntry::action("Hide Sidebar", Intent::HideSidebar)
}

fn reopen_entry() -> MenuEntry {
    sends(REOPEN, Command::ReopenClosedTab)
}

fn sends(
    label: &str,
    command: Command,
) -> MenuEntry {
    MenuEntry::action(label, Intent::Send(command))
}

fn of_the_space((space, own): (&ProjectId, Vec<MenuEntry>)) -> Vec<MenuEntry> {
    let creating = [
        sends("New Thread", Command::NewThread(space.clone())),
        sends("New Folder", Command::CreateFolder(None)),
        MenuEntry::Separator,
    ];
    let own: Vec<MenuEntry> = own.into_iter().filter_map(beside_creating).collect();
    let after = (!own.is_empty()).then_some(MenuEntry::Separator);
    creating.into_iter().chain(own).chain(after).collect()
}

fn beside_creating(mut entry: MenuEntry) -> Option<MenuEntry> {
    if let MenuEntry::Action { label, intent, .. } = &mut entry {
        match intent {
            Intent::NewFolderIn(_) => return None,
            Intent::RenameSpace(_) => *label = "Rename Space".into(),
            _ => {},
        }
    }
    Some(entry)
}

fn side_toggle(side: DockSide) -> MenuEntry {
    let (check, other) = match side {
        DockSide::Left => (Check::Off, DockSide::Right),
        DockSide::Right => (Check::On, DockSide::Left),
    };
    let intent = Intent::Send(Command::SetSidebarSide(other));
    MenuEntry::toggle("Sidebar on the Right", (check, intent))
}

impl Sidebar {
    pub(crate) fn open_sidebar_menu(
        &mut self,
        at: Point<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if !self.scope.is_window_wide() {
            return Self::pop_menu((vec![hide_entry()], at), window, cx);
        }
        let space = self.data.active_project();
        let offered = (self.reopenable)(cx).then(reopen_entry);
        let reopen = offered.unwrap_or_else(|| MenuEntry::unavailable(REOPEN));
        let shown = space
            .as_ref()
            .map(|space| (space, self.space_entries(space)));
        let entries = sidebar_menu(shown, self.panel.side(), reopen);
        Self::pop_menu((entries, at), window, cx);
    }

    pub(crate) fn hide(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.panel.visibility() == Visibility::Closed {
            return self.end_peek(cx);
        }
        self.toggle(window, cx);
    }
}

#[cfg(test)]
mod tests {
    use std::cell::Cell;
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{Entity, Modifiers, MouseButton, VisualTestContext, size};
    use sidebar::Focus;

    use super::*;
    use crate::chrome::Peek;
    use crate::test_support::context_press;
    use crate::test_support::prelude::*;

    const PAST_THE_SLIDE: Duration = Duration::from_secs(1);
    const SPACE_ENTRIES: &[&str] = &["New Thread", "New Folder", "-"];

    fn labelled(entries: &[MenuEntry]) -> Vec<&str> {
        entries
            .iter()
            .map(|entry| match entry {
                MenuEntry::Action { label, .. }
                | MenuEntry::Submenu { label, .. }
                | MenuEntry::Unavailable { label, .. } => label,
                MenuEntry::Separator => "-",
            })
            .collect()
    }

    fn intents(entries: &[MenuEntry]) -> Vec<Intent> {
        entries
            .iter()
            .filter_map(|entry| match entry {
                MenuEntry::Action { intent, .. } => Some(intent.clone()),
                MenuEntry::Separator
                | MenuEntry::Unavailable { .. }
                | MenuEntry::Submenu { .. } => None,
            })
            .collect()
    }

    fn wanted(space: &[&'static str]) -> Vec<&'static str> {
        let before = ["Hide Sidebar", "-"];
        let after = [
            "Edit Theme…",
            "Settings…",
            "-",
            "Reopen Closed Tab",
            "-",
            "Sidebar on the Right",
        ];
        let found = before.iter().chain(space).chain(after.iter());
        found.copied().collect()
    }

    #[test]
    fn the_sidebar_menu_lists_its_actions() {
        let space = ProjectId::from("inv");
        let cases = [(Some(&space), SPACE_ENTRIES), (None, &[])];
        for (shown, creating) in cases {
            let shown = shown.map(|space| (space, Vec::new()));
            let entries = sidebar_menu(shown, DockSide::Left, reopen_entry());
            assert_eq!(labelled(&entries), wanted(creating), "{creating:?}");
        }
        let sent = [
            Intent::HideSidebar,
            Intent::Send(Command::NewThread(space.clone())),
            Intent::Send(Command::CreateFolder(None)),
            Intent::Send(Command::EditTheme),
            Intent::Send(Command::OpenSettings),
            Intent::Send(Command::ReopenClosedTab),
            Intent::Send(Command::SetSidebarSide(DockSide::Right)),
        ];
        let shown = Some((&space, Vec::new()));
        let entries = sidebar_menu(shown, DockSide::Left, reopen_entry());
        assert_eq!(intents(&entries), sent);
    }

    #[test]
    fn sidebar_on_the_right_is_checked_when_docked_right_and_asks_for_the_other_side() {
        let cases = [
            (DockSide::Left, Check::Off, DockSide::Right),
            (DockSide::Right, Check::On, DockSide::Left),
        ];
        for (side, check, other) in cases {
            let entries = sidebar_menu(None, side, reopen_entry());
            let intent = Intent::Send(Command::SetSidebarSide(other));
            let toggle = MenuEntry::toggle("Sidebar on the Right", (check, intent));
            assert_eq!(entries.last(), Some(&toggle), "{side:?}");
        }
    }

    fn hidden(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) -> (Visibility, bool) {
        sidebar.read_with(cx, |this, _| {
            (this.panel.visibility(), this.peek.is_wanted())
        })
    }

    fn peek_shown(
        sidebar: &Entity<Sidebar>,
        cx: &mut VisualTestContext,
    ) {
        let time = Rc::new(Cell::new(Instant::now()));
        let read = Rc::clone(&time);
        sidebar.update(cx, |this, _| {
            this.peek = Peek::new(Rc::new(move || read.get()));
        });
        sidebar.update_in(cx, Sidebar::toggle);
        sidebar.update(cx, Sidebar::begin_peek);
        time.set(time.get() + PAST_THE_SLIDE);
        sidebar.update(cx, |_, cx| cx.notify());
    }

    type Prepare = fn(&Entity<Sidebar>, &mut VisualTestContext);

    #[gpui::test]
    fn hide_sidebar_closes_it(cx: &mut TestAppContext) {
        let docked: Prepare = |_, _| {};
        let cases = [
            ("docked", 1200.0, docked),
            ("drawer", 600.0, docked),
            ("peek", 1200.0, peek_shown),
        ];
        for (name, width, prepare) in cases {
            let popped = answer_menus_with(&mut *cx, Some(vec![0]));
            let (_, sidebar, cx) = open(&mut *cx, DemoShell::reference());
            cx.simulate_resize(size(px(width), px(800.0)));
            prepare(&sidebar, cx);
            cx.run_until_parked();
            context_press(cx, "sidebar-footer");
            assert_eq!(popped.borrow().len(), 1, "{name}");
            let closed = (Visibility::Closed, false);
            assert_eq!(hidden(&sidebar, cx), closed, "{name}");
        }
    }

    fn still(cx: &mut VisualTestContext) {
        cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
    }

    #[gpui::test]
    fn the_empty_area_also_offers_the_space_s_own_actions(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (_, _, cx) = open(cx, DemoShell::rich().with_git_space_actions());
        context_press(cx, "sidebar-footer");
        let labels = menu_labels(&popped.borrow()[0].entries);
        let wanted = [
            "New Folder",
            "-",
            "Rename Space",
            "Change icon…",
            "Import a Repo…",
            "-",
            "Delete Space…",
            "-",
            "Edit Theme…",
        ];
        assert_eq!(labels[3..12], wanted.map(String::from), "{labels:?}");
    }

    #[gpui::test]
    fn renaming_the_space_from_the_empty_area_edits_its_name(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![5]));
        let (recorder, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        context_press(cx, "sidebar-footer");
        cx.simulate_input("Atlas");
        cx.simulate_keystrokes("enter");
        cx.run_until_parked();
        let sent = recorder.sent();
        let renamed = matches!(&sent[..], [Command::RenameProject { name, .. }] if name == "Atlas");
        assert!(renamed, "{sent:?}");
    }

    #[gpui::test]
    fn changing_the_icon_from_the_empty_area_opens_its_editor(cx: &mut TestAppContext) {
        answer_menus_with(cx, Some(vec![6]));
        let (_, _, cx) = open(cx, DemoShell::rich());
        still(cx);
        context_press(cx, "sidebar-footer");
        assert!(cx.debug_bounds("icon-editor").is_some());
    }

    fn right_click(
        at: Point<Pixels>,
        cx: &mut VisualTestContext,
    ) {
        cx.simulate_mouse_down(at, MouseButton::Right, Modifiers::none());
        cx.simulate_mouse_up(at, MouseButton::Right, Modifiers::none());
        cx.run_until_parked();
    }

    fn asked(popped: &Popped) -> Vec<String> {
        let popped = popped.borrow();
        let firsts = popped.iter().map(|request| menu_labels(&request.entries));
        firsts
            .filter_map(|labels| labels.first().cloned())
            .collect()
    }

    #[gpui::test]
    fn a_row_right_click_opens_only_the_row_menu(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let (_, sidebar, cx) = open(cx, DemoShell::reference());
        let row = sidebar.read_with(cx, |this, _| this.row_bounds.of(&RowId::from("chat")));
        right_click(row.expect("the row is drawn").center(), cx);
        assert_eq!(asked(&popped), ["Rename"]);
    }

    fn under_the_mode_bar(cx: &mut VisualTestContext) -> Point<Pixels> {
        let bar = cx.debug_bounds("mode-bar").expect("mode-bar");
        point(bar.center().x, bar.bottom() + px(18.0))
    }

    fn files(
        popped: &Popped,
        cx: &mut TestAppContext,
        mode: Mode,
    ) -> Vec<String> {
        popped.borrow_mut().clear();
        let data = with_changes_panel(DemoShell::reference().with_focus(Focus::Workspace));
        let (_, sidebar, cx) = open(cx, data);
        sidebar.update(cx, |this, cx| this.set_mode(mode, cx));
        cx.run_until_parked();
        let at = under_the_mode_bar(cx);
        right_click(at, cx);
        asked(popped)
    }

    #[gpui::test]
    fn a_chat_sidebar_menu_only_hides_the_sidebar(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, Some(vec![0]));
        let (recorder, sidebar, cx) = open_chat(cx, DemoShell::rich());
        sidebar.update_in(cx, Sidebar::toggle);
        cx.run_until_parked();
        context_press(cx, "sidebar-footer");
        let menus = popped
            .borrow()
            .iter()
            .map(|asked| menu_labels(&asked.entries))
            .collect::<Vec<_>>();
        assert_eq!(menus, [vec!["Hide Sidebar".to_owned()]]);
        assert_eq!(hidden(&sidebar, cx), (Visibility::Closed, false));
        assert_eq!(recorder.sent(), vec![]);
    }

    #[gpui::test]
    fn a_file_row_right_click_opens_only_the_file_menu(cx: &mut TestAppContext) {
        let popped = answer_menus_with(cx, None);
        let cases: [(Mode, &[&str]); 2] = [(Mode::Files, &["New File"]), (changes_mode(), &[])];
        for (mode, menus) in cases {
            assert_eq!(files(&popped, &mut *cx, mode.clone()), menus, "{mode:?}");
        }
    }
}
