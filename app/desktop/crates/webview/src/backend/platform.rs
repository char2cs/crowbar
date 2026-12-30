use crate::backend::desktop::alert_asking::AlertAsking;
use crate::backend::desktop::desktop_settings::DesktopSettings;
use crate::backend::desktop::file_choosing::FileChoosing;
use crate::backend::desktop::menu_popping::MenuPopping;
use crate::backend::view_driver::browsing_data::BrowsingData;
use crate::backend::view_driver::page_control::PageControl;
use crate::backend::view_driver::view_capture::ViewCapture;
use crate::backend::view_driver::view_cutout::ViewCutout;
use crate::backend::view_driver::view_focus::ViewFocus;
use crate::backend::view_driver::view_layout::ViewLayout;
use crate::backend::view_driver::view_lifecycle::ViewLifecycle;
use crate::backend::view_driver::view_parent::ViewParent;
use crate::backend::view_driver::view_probe::ViewProbe;
use crate::backend::view_driver::view_slide::ViewSlide;
use crate::backend::view_driver::view_window::ViewWindow;

pub trait Platform:
    ViewLifecycle
    + ViewParent
    + ViewLayout
    + ViewCutout
    + ViewSlide
    + PageControl
    + ViewProbe
    + ViewFocus
    + ViewWindow
    + ViewCapture
    + BrowsingData
    + DesktopSettings
    + FileChoosing
    + MenuPopping
    + AlertAsking
{
}
