use std::{
    path::PathBuf,
    sync::mpsc,
    time::{Duration, Instant},
};

use eframe::egui::{
    self, Align2, Color32, CornerRadius, FontId, Frame, Margin, Stroke, Vec2, ViewportCommand,
};
use serde::Serialize;
use windows_sys::{
    Win32::Foundation::RECT,
    Win32::UI::WindowsAndMessaging::{SystemParametersInfoW, SPI_GETWORKAREA},
};

use crate::PopupRequest;

const WIDTH: f32 = 380.0;
const HEIGHT: f32 = 270.0;
const MARGIN: f64 = 16.0;

pub(super) fn run(request: PopupRequest) -> Result<(), String> {
    eframe::run_native(
        "OrganizerV2",
        native_options(),
        Box::new(move |_creation_context| Ok(Box::new(PopupApp::new(request)))),
    )
    .map_err(|error| format!("egui popup failed: {error}"))
}

fn native_options() -> eframe::NativeOptions {
    eframe::NativeOptions {
        renderer: eframe::Renderer::Glow,
        viewport: egui::ViewportBuilder::default()
            .with_inner_size([WIDTH, HEIGHT])
            .with_min_inner_size([WIDTH, HEIGHT])
            .with_max_inner_size([WIDTH, HEIGHT])
            .with_resizable(false)
            .with_decorations(false)
            .with_transparent(true)
            .with_always_on_top()
            .with_taskbar(false)
            .with_active(false),
        event_loop_builder: Some(Box::new(configure_winit_event_loop)),
        ..Default::default()
    }
}

fn configure_winit_event_loop<T>(builder: &mut winit::event_loop::EventLoopBuilder<T>) {
    use winit::platform::windows::EventLoopBuilderExtWindows;
    builder.with_any_thread(true);
}

struct PopupApp {
    request: PopupRequest,
    selected: String,
    status: String,
    deadline: Option<Instant>,
    placed: bool,
    rendered_frames: u8,
    ready_sent: bool,
}

impl PopupApp {
    fn new(request: PopupRequest) -> Self {
        let selected = request
            .choices
            .first()
            .map(|choice| choice.id.clone())
            .unwrap_or_default();
        Self {
            deadline: None,
            request,
            selected,
            status: "Drag and drop to copy. Original stays in Organizer.".to_string(),
            placed: false,
            rendered_frames: 0,
            ready_sent: false,
        }
    }

    fn selected_name(&self) -> &str {
        self.request
            .choices
            .iter()
            .find(|choice| choice.id == self.selected)
            .map(|choice| choice.name.as_str())
            .unwrap_or("Choose destination")
    }

    fn close(&self, context: &egui::Context) {
        context.send_viewport_cmd(ViewportCommand::Close);
    }

    fn send_action(&mut self, action: &str, context: &egui::Context) {
        let payload = ActionPayload {
            action,
            selection: &self.selected,
        };
        match post_callback(&self.request, "/action", Some(&payload)) {
            Ok(()) => self.close(context),
            Err(error) => self.status = format!("Action failed: {error}"),
        }
    }

    fn start_drag(&mut self, frame: &eframe::Frame) {
        self.status = "Native copy drag in progress…".to_string();
        let path = PathBuf::from(&self.request.file);
        let (sender, receiver) = mpsc::channel();
        let options = drag::Options {
            mode: drag::DragMode::Copy,
            ..Default::default()
        };
        let result = drag::start_drag(
            frame,
            drag::DragItem::Files(vec![path.clone()]),
            drag::Image::File(path),
            move |result, _cursor_position| {
                let _ = sender.send(result);
            },
            options,
        );
        self.status = match (result, receiver.try_recv()) {
            (Ok(()), Ok(drag::DragResult::Dropped)) => {
                "Drop accepted. Verify the copy in Explorer.".to_string()
            }
            (Ok(()), Ok(drag::DragResult::Cancel)) => {
                "Drag cancelled. Original preserved.".to_string()
            }
            (Err(error), _) => format!("Drag failed: {error}"),
            (Ok(()), Err(_)) => "Drag finished. Original preserved.".to_string(),
        };
    }
}

impl eframe::App for PopupApp {
    fn ui(&mut self, root_ui: &mut egui::Ui, frame: &mut eframe::Frame) {
        let context = root_ui.ctx().clone();
        let now = Instant::now();
        let card = Frame::new()
            .fill(Color32::from_rgb(255, 255, 255))
            .stroke(Stroke::new(1.0, Color32::from_rgb(222, 229, 239)))
            .corner_radius(CornerRadius::same(17))
            .inner_margin(Margin::same(14));
        let response = card
            .show(root_ui, |ui| {
                ui.horizontal(|ui| {
                    ui.label(
                        egui::RichText::new("✓  File organized")
                            .size(13.0)
                            .strong()
                            .color(Color32::from_rgb(32, 38, 51)),
                    );
                    ui.with_layout(egui::Layout::right_to_left(egui::Align::Center), |ui| {
                        if ui
                            .button(egui::RichText::new("×").size(20.0))
                            .on_hover_text("Dismiss")
                            .clicked()
                        {
                            self.close(&context);
                        }
                    });
                });

                ui.add_space(8.0);
                let drag_frame = Frame::new()
                    .fill(Color32::from_rgb(236, 244, 255))
                    .stroke(Stroke::new(1.0, Color32::from_rgb(139, 173, 204)))
                    .corner_radius(CornerRadius::same(10))
                    .inner_margin(Margin::same(10));
                let drag_response = drag_frame
                    .show(ui, |ui| {
                        ui.horizontal(|ui| {
                            file_type_icon(ui, &self.request.file);
                            ui.vertical(|ui| {
                                ui.add(
                                    egui::Label::new(
                                        egui::RichText::new(file_name(&self.request.file))
                                            .size(12.0)
                                            .strong()
                                            .color(Color32::from_rgb(32, 38, 51)),
                                    )
                                    .truncate(),
                                );
                                ui.add(
                                    egui::Label::new(
                                        egui::RichText::new(format!(
                                            "Moved to {} · {}",
                                            self.request.category, self.request.file
                                        ))
                                        .size(11.0)
                                        .color(Color32::from_rgb(82, 98, 118)),
                                    )
                                    .truncate(),
                                );
                            });
                        });
                    })
                    .response
                    .interact(egui::Sense::drag());

                if self.request.drag_enabled && drag_response.drag_started() {
                    self.start_drag(frame);
                    self.deadline =
                        Some(Instant::now() + Duration::from_secs(self.request.duration));
                }

                ui.add_space(7.0);
                ui.label(
                    egui::RichText::new("Move file to")
                        .size(11.0)
                        .strong()
                        .color(Color32::from_rgb(32, 38, 51)),
                );
                egui::ComboBox::from_id_salt("organizer-destination")
                    .selected_text(self.selected_name())
                    .width(ui.available_width())
                    .show_ui(ui, |ui| {
                        for choice in &self.request.choices {
                            ui.selectable_value(
                                &mut self.selected,
                                choice.id.clone(),
                                choice.name.as_str(),
                            );
                        }
                    });

                ui.add_space(5.0);
                ui.horizontal(|ui| {
                    if self.request.open_location && ui.button("Open Location").clicked() {
                        self.send_action("open_location", &context);
                    }
                    if self.request.open_file && ui.button("Open File").clicked() {
                        self.send_action("open_file", &context);
                    }
                    if self.request.confirm && ui.button("Confirm").clicked() {
                        self.send_action("confirm", &context);
                    }
                });
                ui.add_space(4.0);
                ui.add(
                    egui::Label::new(
                        egui::RichText::new(&self.status)
                            .size(11.0)
                            .color(Color32::from_rgb(81, 97, 119)),
                    )
                    .truncate(),
                );
            })
            .response;

        if response.hovered() {
            self.deadline = Some(now + Duration::from_secs(self.request.duration));
        } else if let Some(deadline) = self.deadline {
            if now >= deadline {
                self.close(&context);
                return;
            }
        } else {
            // Start the configured timeout only after the first complete UI
            // frame, not while the renderer and native window are starting.
            self.deadline = Some(now + Duration::from_secs(self.request.duration));
        }

        if !self.placed {
            if let Some(window) = frame.winit_window() {
                place_bottom_right(window.as_ref());
                self.placed = true;
            }
        }
        if !self.ready_sent {
            if should_send_ready(self.rendered_frames) {
                if let Err(error) =
                    post_callback::<ActionPayload<'_>>(&self.request, "/ready", None)
                {
                    self.status = format!("Popup startup failed: {error}");
                    self.close(&context);
                } else {
                    self.ready_sent = true;
                }
            } else {
                self.rendered_frames = 1;
            }
        }

        if !self.ready_sent {
            context.request_repaint_after(Duration::from_millis(30));
        } else if let Some(deadline) = self.deadline {
            context.request_repaint_after(deadline.saturating_duration_since(now));
        }
    }
}

fn should_send_ready(rendered_frames: u8) -> bool {
    rendered_frames > 0
}

#[derive(Serialize)]
struct ActionPayload<'a> {
    action: &'a str,
    selection: &'a str,
}

fn post_callback<T: Serialize>(
    request: &PopupRequest,
    endpoint: &str,
    payload: Option<&T>,
) -> Result<(), String> {
    let agent: ureq::Agent = ureq::Agent::config_builder()
        .proxy(None)
        .timeout_global(Some(Duration::from_secs(3)))
        .build()
        .into();
    let url = format!("http://{}{endpoint}", request.callback);
    let call = agent.post(url).header("X-Organizer-Key", &request.token);
    let response = if let Some(payload) = payload {
        let body =
            serde_json::to_vec(payload).map_err(|_| "encode callback payload".to_string())?;
        call.send(body)
    } else {
        call.send_empty()
    }
    .map_err(|error| format!("callback request failed: {error}"))?;
    if response.status() != 204 {
        return Err(format!("callback returned HTTP {}", response.status()));
    }
    Ok(())
}

fn file_name(path: &str) -> &str {
    path.rsplit(['\\', '/']).next().unwrap_or(path)
}

fn file_type_icon(ui: &mut egui::Ui, path: &str) {
    let extension = path
        .rsplit_once('.')
        .map(|(_, extension)| extension.to_ascii_lowercase())
        .unwrap_or_default();
    let (label, color) = match extension.as_str() {
        "png" | "jpg" | "jpeg" | "gif" | "webp" | "svg" => ("IMG", Color32::from_rgb(54, 133, 98)),
        "zip" | "rar" | "7z" | "tar" | "gz" => ("ZIP", Color32::from_rgb(142, 103, 54)),
        "pdf" => ("PDF", Color32::from_rgb(182, 70, 66)),
        "doc" | "docx" | "txt" | "md" => ("DOC", Color32::from_rgb(60, 111, 176)),
        _ => ("FILE", Color32::from_rgb(91, 113, 143)),
    };
    let (rect, _) = ui.allocate_exact_size(Vec2::splat(34.0), egui::Sense::hover());
    ui.painter().rect_filled(rect, CornerRadius::same(7), color);
    ui.painter().text(
        rect.center(),
        Align2::CENTER_CENTER,
        label,
        FontId::proportional(9.0),
        Color32::WHITE,
    );
}

fn place_bottom_right(window: &winit::window::Window) {
    let mut work_area = RECT {
        left: 0,
        top: 0,
        right: 0,
        bottom: 0,
    };
    let ok = unsafe {
        SystemParametersInfoW(SPI_GETWORKAREA, 0, (&mut work_area as *mut RECT).cast(), 0)
    };
    if ok == 0 {
        return;
    }
    let scale = window.scale_factor();
    let width = (WIDTH as f64 * scale).round() as i32;
    let height = (HEIGHT as f64 * scale).round() as i32;
    let margin = (MARGIN * scale).round() as i32;
    let x = (work_area.right - width - margin).max(work_area.left);
    let y = (work_area.bottom - height - margin).max(work_area.top);
    window.set_outer_position(winit::dpi::PhysicalPosition::new(x, y));
}

#[cfg(test)]
mod tests {
    use super::{configure_winit_event_loop, should_send_ready, PopupApp};
    use crate::parse_popup_payload;

    #[test]
    fn popup_signals_ready_only_after_a_completed_ui_frame() {
        assert!(!should_send_ready(0));
        assert!(should_send_ready(1));
    }

    #[test]
    fn popup_timeout_is_not_armed_before_the_first_ui_frame() {
        let payload = r#"{
            "file":"C:\\Downloads\\file.txt",
            "category":"Documents",
            "event":"event-1",
            "callback":"127.0.0.1:45219",
            "token":"0123456789abcdef",
            "duration":1,
            "position":"bottom_right",
            "dragEnabled":true,
            "choices":[{"id":"current","name":"Downloads"}],
            "openFile":true,
            "openLocation":true,
            "confirm":true
        }"#;
        let request = parse_popup_payload(payload).expect("valid popup payload");
        let popup = PopupApp::new(request);
        assert!(popup.deadline.is_none());
    }

    #[test]
    fn eframe_event_loop_can_start_on_the_locked_go_thread() {
        let result = std::thread::spawn(|| {
            let mut builder = winit::event_loop::EventLoop::<()>::builder();
            configure_winit_event_loop(&mut builder);
            builder
                .build()
                .map(|_| ())
                .map_err(|error| error.to_string())
        })
        .join();
        assert!(result.is_ok(), "event-loop thread panicked");
        assert!(
            result.unwrap().is_ok(),
            "Winit event loop failed on the locked Go thread"
        );
    }
}
