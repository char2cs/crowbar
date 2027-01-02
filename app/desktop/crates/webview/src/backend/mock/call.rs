use crate::dialog::alert::AlertRequest;
use crate::dialog::chooser::FileChoice;
use crate::dialog::menu::MenuRequest;
use crate::hosted_page::view::Bounds;
use crate::hosted_page::view::Color;
use crate::hosted_page::view::Corners;
use crate::hosted_page::view::Id;
use crate::hosted_page::view::Kind;
use crate::hosted_page::view::ParentWindow;
use crate::hosted_page::view::Placement;
use crate::hosted_page::view::Visibility;

#[derive(Debug, Clone, PartialEq)]
pub enum Call {
    Create {
        id: Id,
        parent: ParentWindow,
        url: String,
        kind: Kind,
        bounds: Bounds,
        visibility: Visibility,
        background: Option<Color>,
    },
    Place {
        id: Id,
        placement: Placement,
    },
    Darken {
        id: Id,
        amount: f32,
    },
    LieUnderACard {
        id: Id,
        side: Option<platform::CardSide>,
    },
    SetTouches {
        id: Id,
        touches: platform::Touches,
    },
    PlaceWithKeyboard {
        id: Id,
        placement: Placement,
        motion: platform::KeyboardMotion,
    },
    SetVisibility {
        id: Id,
        visibility: Visibility,
    },
    SetCutout {
        id: Id,
        hole: Option<Bounds>,
    },
    SetCorners {
        id: Id,
        corners: Corners,
    },
    SetBackground {
        id: Id,
        color: Color,
    },
    Eval {
        id: Id,
        script: String,
    },
    Navigate {
        id: Id,
        url: String,
    },
    Readdress {
        id: Id,
        url: String,
    },
    Zoom {
        id: Id,
        factor: f64,
    },
    Ask {
        id: Id,
        script: String,
    },
    Focus {
        id: Id,
    },
    FocusParent {
        id: Id,
    },
    MoveWindow {
        id: Id,
    },
    Capture {
        id: Id,
    },
    Reveal {
        id: Id,
    },
    Settle,
    ClearBrowsingData,
    FollowCaret,
    FollowMotion,
    DrawWidgetsIn {
        scheme: crate::backend::desktop::color_scheme::ColorScheme,
    },
    ChooseFiles {
        parent: ParentWindow,
        choice: FileChoice,
    },
    PopupMenu {
        parent: ParentWindow,
        request: MenuRequest,
    },
    AskAlert {
        parent: ParentWindow,
        request: AlertRequest,
    },
    DismissAlerts {
        parent: ParentWindow,
    },
    RaiseAlert {
        parent: ParentWindow,
    },
    Reparent {
        id: Id,
        parent: ParentWindow,
    },
    Destroy {
        id: Id,
    },
}
