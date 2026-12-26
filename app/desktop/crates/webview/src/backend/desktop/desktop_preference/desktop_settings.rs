use crate::backend::desktop::caret_blink::CaretReport;
use crate::backend::desktop::color_scheme::ColorScheme;
use crate::backend::desktop::motion_report::MotionReport;
use crate::error::Result;

pub trait DesktopSettings {
    fn follow_caret(
        &self,
        report: CaretReport,
    ) -> Result<()>;

    fn follow_motion(
        &self,
        report: MotionReport,
    ) -> Result<()>;

    fn draw_widgets_in(
        &self,
        scheme: ColorScheme,
    ) -> Result<()>;
}
