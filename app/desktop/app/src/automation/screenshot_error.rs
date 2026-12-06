#[derive(Debug, thiserror::Error)]
pub(crate) enum ScreenshotError {
    #[cfg(target_os = "linux")]
    #[error("the window is not an X11 window")]
    NotX11,
    #[cfg(not(target_os = "linux"))]
    #[error("this platform cannot capture the window")]
    Unsupported,
    #[error("the display refused the capture: {0}")]
    Display(String),
    #[error("the capture holds {actual} bytes, expected {expected}")]
    Size { actual: usize, expected: usize },
    #[error("the png could not be written: {0}")]
    Encode(#[from] image::ImageError),
}
