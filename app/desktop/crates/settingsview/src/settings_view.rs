#[cfg(feature = "automation")]
mod automation;
mod dialog;
mod fitted;
mod input;
mod native_prompt;
mod sync;
mod view_config;

#[cfg(feature = "automation")]
pub use automation::Shown;
#[cfg(feature = "automation")]
pub use automation::ShownGroup;
#[cfg(feature = "automation")]
pub use automation::ShownRow;
use view_config::SchemaSource;
pub use view_config::ViewConfig;

use std::rc::Rc;

use chord::Primary;
use gpui::{
    App, AppContext as _, AsyncApp, Context, Entity, FocusHandle, InteractiveElement as _,
    IntoElement, ParentElement, Pixels, Render, ScrollHandle, Styled as _, WeakEntity, Window, div,
};
use settings::{Change, PageId, RecordBackend, Subscription};
use ui::{Surface, TextInput, TextInputEvent, TextInputStyle, Theme};

use crate::frame::Fields;
use crate::frame::{COLUMN, PaneWidth};
use crate::interaction::Intent;
use crate::interaction::Lift;
use crate::interaction::OpenedDialog;
use crate::interaction::Runner as _;
use crate::interaction::Sink;
use crate::interaction::WebviewHost;
use crate::screen::focus_walk::walking;
use crate::screen::{PermissionsDialog, ReviewDialog, notice_view};

const SEARCH_PLACEHOLDER: &str = "Search";

pub struct SettingsView {
    pub(crate) state: settings::State,
    pub(crate) settings: Rc<dyn settings::Backend>,
    pub(crate) records: Rc<dyn RecordBackend>,
    pub(crate) fields: Fields,
    pub(crate) search: Entity<TextInput>,
    pub(crate) scroll: ScrollHandle,
    pub(crate) focus: FocusHandle,
    pub(crate) width: PaneWidth,
    room: Pixels,
    pub(crate) notice: Option<String>,
    pub(crate) lift: Option<Lift>,
    pub(crate) webviews: Option<Rc<dyn WebviewHost>>,
    pub(crate) webview: Option<String>,
    dialog: Option<OpenedDialog>,
    schemas: Option<SchemaSource>,
    leaving: ui::WindowBound,
    _subscriptions: Vec<gpui::Subscription>,
    _changes: Subscription,
}

impl SettingsView {
    pub fn new(
        config: ViewConfig,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let snapshot = config.settings.snapshot();
        let state = settings::State::new(
            config.schema,
            snapshot,
            config.page.as_ref(),
            Primary::native(),
        );
        let (search, typing) = search_field(window, cx);
        let changes = follow_backend(config.settings.as_ref(), cx);
        let mut view = Self {
            state,
            settings: config.settings,
            records: config.records,
            fields: Fields::default(),
            search,
            scroll: ScrollHandle::new(),
            focus: cx.focus_handle(),
            width: PaneWidth::default(),
            room: COLUMN,
            notice: None,
            lift: None,
            webviews: config.webviews,
            webview: None,
            dialog: None,
            schemas: config.schemas,
            leaving: ui::WindowBound::default(),
            _subscriptions: vec![typing],
            _changes: changes,
        };
        view.follow_agents();
        view.sync_webview();
        view
    }

    pub fn focus(
        &self,
        window: &mut Window,
        cx: &mut App,
    ) {
        if self.width.is_narrow() {
            return window.focus(&self.focus, cx);
        }
        self.search
            .update(cx, |search, cx| search.focus(window, cx));
    }

    pub fn show_page(
        &mut self,
        page: &PageId,
        cx: &mut Context<'_, Self>,
    ) {
        self.notice = None;
        self.search.update(cx, |input, cx| input.set_text("", cx));
        self.state.set_query("");
        self.state.select_page(page);
        self.fields.sync(&self.state, cx);
        self.settle();
        cx.notify();
    }

    #[must_use]
    pub fn with_query(
        mut self,
        query: Option<&str>,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let Some(query) = query else {
            return self;
        };
        self.state.set_query(query);
        self.search
            .update(cx, |input, cx| input.set_text(query, cx));
        self
    }

    fn ensure_fields(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let missing: Vec<settings::Row> = self.state.page().map_or_else(Vec::new, |page| {
            page.rows()
                .filter(|row| self.fields.get(row.key()).is_none())
                .cloned()
                .collect()
        });
        let mut added = false;
        for row in &missing {
            let text = self.state.field_text(row);
            added |= input::build(&mut self.fields, (row, &text), (window, cx));
        }
        if !added && !self.leaving.moved(window) {
            return;
        }
        let rows: Vec<settings::Row> = self.state.schema().rows().cloned().collect();
        let held = input::hear_leaving(&self.fields, &rows, (window, cx));
        self.leaving.hold(window, held);
    }
}

fn search_field(
    window: &Window,
    cx: &mut Context<'_, SettingsView>,
) -> (Entity<TextInput>, gpui::Subscription) {
    let search = cx.new(|cx| TextInput::new(SEARCH_PLACEHOLDER, cx).style(TextInputStyle::Bare));
    let typing = cx.subscribe_in(
        &search,
        window,
        |view, _, event: &TextInputEvent, window, cx| {
            view.run(Intent::Search(event.clone()), window, cx);
        },
    );
    (search, typing)
}

fn sink_to(owner: Entity<SettingsView>) -> Sink {
    Sink::new(move |intent, window, cx| {
        owner.update(cx, |view, cx| view.run(intent, window, cx));
    })
}

fn follow_backend(
    settings: &dyn settings::Backend,
    cx: &mut Context<'_, SettingsView>,
) -> Subscription {
    let weak = cx.weak_entity();
    let handle = cx.to_async();
    settings.subscribe(Rc::new(move |change| {
        let (weak, change) = (weak.clone(), change.clone());
        handle
            .spawn(async move |cx| forward(&weak, &change, cx))
            .detach();
    }))
}

fn forward(
    weak: &WeakEntity<SettingsView>,
    change: &Change,
    cx: &mut AsyncApp,
) {
    drop(weak.update(cx, |view, cx| view.on_change(change, cx)));
}

impl Render for SettingsView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let theme = Theme::of(window, cx);
        let permissions = self.permissions_shown().map(|(extension, sheet)| {
            PermissionsDialog::new(extension, sheet, sink_to(cx.entity())).over_the_window()
        });
        let review = self
            .review_shown()
            .map(|shown| ReviewDialog::new(shown.clone(), sink_to(cx.entity())).over_the_window());
        walking(div())
            .debug_selector(|| "settings-view".to_owned())
            .relative()
            .size_full()
            .text_color(theme.palette(Surface::Window).foreground())
            .font_family(theme.ui_family())
            .child(Self::fitted(cx.entity()))
            .children(self.notice.as_deref().map(notice_view))
            .children(permissions)
            .children(review)
    }
}

impl Drop for SettingsView {
    fn drop(&mut self) {
        self.close_webview();
    }
}

impl std::fmt::Debug for SettingsView {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("SettingsView")
            .finish_non_exhaustive()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use settings::{Key, Read as _, Value};

    use crate::interaction::Intent;
    use crate::test_support::{inspect, open, row, run};

    #[gpui::test]
    fn a_toggle_reaches_the_backend_and_the_row_becomes_resettable(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let target = row("sidebarFollowsFocus");
        run(&harness, Intent::Toggle(target.clone()), cx);
        assert_eq!(
            harness.backend.get(&Key::new("sidebarFollowsFocus")),
            Some(Value::Bool(false))
        );
        assert!(inspect(&harness, cx, |view| view.state.resettable(&target)));
    }

    #[gpui::test]
    fn a_refused_write_goes_back_and_says_so(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let target = row("sidebarFollowsFocus");
        harness.backend.refuse_writes();
        run(&harness, Intent::Toggle(target.clone()), cx);
        assert_eq!(harness.backend.get(target.key()), None);
        assert!(inspect(&harness, cx, |view| view.state.switch_on(&target)));
        assert!(inspect(&harness, cx, |view| view.notice.is_some()));
        run(&harness, Intent::Select("editor".into()), cx);
        assert!(inspect(&harness, cx, |view| view.notice.is_none()));
    }

    #[gpui::test]
    fn a_change_made_elsewhere_shows_up(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .backend
            .publish(&Key::new("sidebarFollowsFocus"), Value::Bool(false));
        cx.run_until_parked();
        assert!(!inspect(&harness, cx, |view| view
            .state
            .switch_on(&row("sidebarFollowsFocus"))));
    }

    #[gpui::test]
    fn a_value_taken_back_elsewhere_leaves_its_row(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let key = Key::new("sidebarFollowsFocus");
        harness.backend.publish(&key, Value::Bool(false));
        cx.run_until_parked();
        harness.backend.withdraw(&key);
        cx.run_until_parked();
        assert!(inspect(&harness, cx, |view| view
            .state
            .switch_on(&row("sidebarFollowsFocus"))));
    }

    #[gpui::test]
    fn a_page_asked_for_clears_the_search_that_hid_it(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        run(
            &harness,
            Intent::Search(ui::TextInputEvent::Changed("scrollback".to_owned())),
            cx,
        );
        harness
            .view
            .update(cx, |view, cx| view.show_page(&"hosts".into(), cx));
        cx.run_until_parked();
        let shown = inspect(&harness, cx, |view| {
            let page = view.state.page().map(|page| page.id().to_string());
            (view.state.query().to_owned(), page)
        });
        assert_eq!(shown, (String::new(), Some("hosts".to_owned())));
        assert!(cx.debug_bounds("settings-page-hosts").is_some());
    }

    #[gpui::test]
    fn every_page_renders_with_and_without_a_search(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        let pages: Vec<_> = inspect(&harness, cx, |view| {
            view.state
                .visible_pages()
                .iter()
                .map(|page| page.id().clone())
                .collect()
        });
        assert_eq!(
            pages.len(),
            settings::default_schema().unwrap().pages().len()
        );
        for page in pages {
            run(&harness, Intent::Select(page.clone()), cx);
            assert_eq!(
                inspect(&harness, cx, |view| view
                    .state
                    .page()
                    .map(|page| page.id().clone())),
                Some(page)
            );
        }
        let typed = Intent::Search(ui::TextInputEvent::Changed("zzzzzz".to_owned()));
        run(&harness, typed, cx);
        assert!(inspect(&harness, cx, |view| view
            .state
            .visible_pages()
            .is_empty()));
    }

    #[gpui::test]
    fn the_query_option_fills_the_search_field(cx: &mut TestAppContext) {
        cx.update(|cx| ui::init(cx).unwrap());
        let backend = crate::test_support::backend();
        let config = crate::settings_view::view_config::ViewConfig::new(
            settings::default_schema().unwrap(),
            std::rc::Rc::new(backend.clone()),
            std::rc::Rc::new(backend),
        );
        let (view, cx) = cx.add_window_view(|window, cx| {
            crate::settings_view::SettingsView::new(config, window, cx).with_query(Some("font"), cx)
        });
        cx.run_until_parked();
        assert_eq!(
            view.read_with(cx, |view, _| view.state.query().to_owned()),
            "font"
        );
    }

    #[gpui::test]
    fn typing_right_after_opening_goes_into_the_search(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx, "appearance");
        harness
            .view
            .update_in(cx, |view, window, cx| view.focus(window, cx));
        cx.simulate_input("git");
        assert_eq!(
            inspect(&harness, cx, |view| view.state.query().to_owned()),
            "git"
        );
    }
}
