//! Opt-in private main-window prototype; all transfer commands stay in App.
use super::{App, Cmd, Popup, Status, View, chrome, model, winui};
use crate::i18n::{code, integer, ltr, rtl, t};
use egui::{Color32 as C, Id, Pos2, Rect, Response, Sense, Stroke, StrokeKind, Ui, pos2, vec2};

const HERO: f32 = 97.0;
const TOOL: f32 = 49.0;
const FOOT: f32 = 31.0;
const CARD: f32 = 121.0;
const GAP: f32 = 10.0;
// In logical points: a saved 1024px window at 150% zoom is only about 683pt wide.
const SIDEBAR_MIN: f32 = 156.0;
const SIDEBAR_COMPACT_ROW: f32 = 156.0;
pub(crate) const PAPER: C = C::from_rgb(249, 250, 254);
pub(crate) const LINE: C = C::from_rgb(216, 224, 244);
pub(crate) const INK: C = C::from_rgb(16, 27, 54);
const SOFT: C = C::from_rgb(228, 233, 248);
const BLUE: C = C::from_rgb(16, 94, 212);
const NAVY: C = C::from_rgb(11, 45, 102);
const MUTED: C = C::from_rgb(51, 66, 105);
const PALE: C = C::from_rgb(197, 219, 255);

#[derive(Clone, Copy, Debug, Default, Eq, PartialEq)]
pub(super) enum Filter {
    #[default]
    All,
    Active,
    Complete,
    Paused,
}
impl Filter {
    fn matches(self, status: Status) -> bool {
        match self {
            Self::All => true,
            Self::Active => status == Status::Downloading,
            Self::Complete => status == Status::Complete,
            Self::Paused => status == Status::Stopped,
        }
    }
}

pub(super) struct State {
    enabled: bool,
    classic: bool,
    pub(super) filter: Filter,
    painted: Filter,
    address: String,
}
impl Default for State {
    fn default() -> Self {
        let enabled = enabled();
        Self {
            enabled,
            classic: false,
            filter: Filter::All,
            painted: Filter::All,
            address: String::new(),
        }
    }
}
pub(crate) fn enabled() -> bool {
    // Build-private, not a saved setting: a shortcut or browser cold start uses the
    // same executable and profile, with no environment variables to propagate.
    option_env!("SDM_BUILD_PRIVATE_REFERENCE_UI") == Some("1")
        || (std::env::var_os("SDM_REFERENCE_UI").is_some_and(|v| v == "1")
            && std::env::var_os("SDM_DATA_DIR").is_some_and(|p| !p.is_empty()))
}
impl State {
    pub(super) fn active(&self, w: f32, h: f32) -> bool {
        self.enabled && !self.classic && w >= 650.0 && h >= 360.0
    }
    pub(super) fn matches(&self, status: Status) -> bool {
        self.filter.matches(status)
    }
    pub(super) fn filter_changed(&mut self) -> bool {
        std::mem::replace(&mut self.painted, self.filter) != self.filter
    }
    pub(super) fn toggle_classic(&mut self) {
        self.classic = !self.classic;
        self.filter = Filter::All;
    }
    pub(super) fn available(&self) -> bool {
        self.enabled
    }
}
pub(super) fn layout_switch_label() -> &'static str {
    word("Switch main layout", "تبديل عرض النافذة الرئيسية")
}

fn word(en: &'static str, ar: &'static str) -> &'static str {
    if code() == "ar" { ar } else { t(en) }
}
fn region(x: f32, y: f32, w: f32, h: f32) -> Rect {
    Rect::from_min_size(pos2(x, y), vec2(w, h))
}
fn wide(full: Rect) -> bool {
    full.width() >= 1160.0 && full.height() >= 720.0
}
pub(super) fn hero_height(full: Rect) -> f32 {
    if wide(full) { 111.0 } else { HERO }
}
fn side(full: Rect) -> f32 {
    (full.width() * 0.176).clamp(SIDEBAR_MIN, 220.0)
}
fn content_top(full: Rect) -> f32 {
    full.top() + hero_height(full) + chrome::MENU_H
}
fn cards(full: Rect) -> bool {
    full.height() >= 510.0
}
fn card_height(full: Rect) -> f32 {
    if wide(full) { 151.0 } else { CARD }
}
fn card_gap(full: Rect) -> f32 {
    if wide(full) { 16.0 } else { GAP }
}
fn footer_h(full: Rect) -> f32 {
    if wide(full) { 41.0 } else { FOOT }
}
fn table_physical(full: Rect) -> Rect {
    let extra = if wide(full) { 3.0 } else { 0.0 };
    let (left, right) = if code() == "ar" {
        (
            full.left() + GAP,
            full.right() - side(full) - 2.0 * GAP - extra,
        )
    } else {
        (
            full.left() + side(full) + 2.0 * GAP + extra,
            full.right() - GAP,
        )
    };
    let y = content_top(full) + TOOL + if wide(full) { 8.0 } else { 0.0 };
    let bottom = full.bottom()
        - footer_h(full)
        - card_gap(full)
        - if cards(full) {
            card_height(full) + card_gap(full)
        } else {
            0.0
        };
    Rect::from_min_max(pos2(left, y), pos2(right, bottom))
}
// Reserve separate visual lanes for the status icon, translated label, and count.
fn filter_lanes(row: Rect, mirrored: bool, has_icon: bool) -> (Pos2, Rect, Pos2) {
    let compact = row.width() < SIDEBAR_COMPACT_ROW;
    let icon_inset = if compact { 13.0 } else { 18.0 };
    let count_inset = if compact { 15.0 } else { 19.0 };
    let icon_x = if mirrored {
        row.right() - icon_inset
    } else {
        row.left() + icon_inset
    };
    let count_x = if mirrored {
        row.left() + count_inset
    } else {
        row.right() - count_inset
    };
    let text_inset = if compact {
        if has_icon { icon_inset + 12.0 } else { 9.0 }
    } else {
        icon_inset + 14.0
    };
    let count_gap = if compact { 15.0 } else { 19.0 };
    let (left, right) = if mirrored {
        (count_x + count_gap, row.right() - text_inset)
    } else {
        (row.left() + text_inset, count_x - count_gap)
    };
    (
        pos2(icon_x, row.center().y),
        region(left, row.top(), right - left, row.height()),
        pos2(count_x, row.center().y),
    )
}

fn quick_label_lane(row: Rect, mirrored: bool) -> (f32, Rect) {
    let compact = row.width() < SIDEBAR_COMPACT_ROW;
    let inset = match (compact, mirrored) {
        (true, _) => 17.0,
        (false, true) => 27.0,
        (false, false) => 22.0,
    };
    let (x, left_gutter, right_gutter) = if mirrored {
        (row.right() - inset, 7.0, inset + if compact { 12.0 } else { 18.0 })
    } else {
        (row.left() + inset, inset + if compact { 12.0 } else { 21.0 }, 7.0)
    };
    (
        x,
        region(
            row.left() + left_gutter,
            row.top(),
            row.width() - left_gutter - right_gutter,
            row.height(),
        ),
    )
}

pub(crate) fn font(size: f32, bold: bool) -> egui::FontId {
    let mut f = if bold {
        winui::tahoma_bold()
    } else {
        winui::tahoma()
    };
    f.size = size;
    f
}
fn label(ui: &Ui, rc: Rect, s: &str, size: f32, bold: bool, color: C, center: bool) {
    let p = ui.painter_at(rc);
    let mut f = font(size, bold);
    let measure = winui::text_width_font(&p, f.clone(), s);
    if measure > rc.width() && size > 11.0 {
        f.size = (size * rc.width() / measure).max(11.0);
    }
    let label = winui::ellipsize(&p, &f, s, rc.width());
    let w = winui::text_width_font(&p, f.clone(), &label);
    let x = if center {
        rc.center().x - w * 0.5
    } else if rtl() {
        rc.right() - w
    } else {
        rc.left()
    };
    winui::text_at(&p, f, x, rc.center().y + size * 0.35, &label, color);
}
fn button(
    ui: &mut Ui,
    rc: Rect,
    id: &'static str,
    s: &str,
    face: C,
    ink: C,
    enabled: bool,
) -> Response {
    let resp = ui.interact(
        rc,
        ui.make_persistent_id(("reference", id)),
        if enabled {
            Sense::click()
        } else {
            Sense::hover()
        },
    );
    winui::expose(&resp, egui::Role::Button, s, enabled, None);
    let face = if resp.hovered() && enabled {
        if face == C::TRANSPARENT {
            PALE
        } else {
            face.gamma_multiply(0.91)
        }
    } else {
        face
    };
    let quick = matches!(id, "schedule" | "sidebar-options" | "about");
    let ar_quick = quick && code() == "ar";
    let compact_quick = quick && rc.width() < SIDEBAR_COMPACT_ROW;
    let (quick_icon_x, quick_cap) = quick_label_lane(rc, ar_quick);
    ui.painter()
        .rect_filled(rc, if id == "add" { 22 } else { 10 }, face);
    if resp.has_focus() {
        ui.painter()
            .rect_stroke(rc, 8, Stroke::new(2.0, BLUE), StrokeKind::Inside);
    }
    let icon = match id {
        "add" => Some((Glyph::Download, C::WHITE)),
        "resume" => Some((Glyph::Play, BLUE)),
        "stop" => Some((Glyph::Pause, C::from_rgb(14, 135, 81))),
        "delete" => Some((Glyph::Trash, C::from_rgb(216, 49, 61))),
        "open" => Some((Glyph::Folder, C::from_rgb(204, 122, 18))),
        "more" => Some((Glyph::More, NAVY)),
        "schedule" => Some((Glyph::Clock, NAVY)),
        "sidebar-options" => Some((Glyph::Settings, NAVY)),
        "about" => Some((Glyph::Info, NAVY)),
        _ => None,
    };
    let text_ink = if enabled { ink } else { blend(ink, face, 0.36) };
    let cap = if let Some((symbol, color)) = icon.filter(|_| rc.width() > 68.0) {
        let c = pos2(
            if quick {
                quick_icon_x
            } else {
                rc.right() - 19.0
            },
            rc.center().y,
        );
        glyph(
            ui.painter(),
            c,
            if id == "add" { 18.0 } else { 15.0 },
            symbol,
            if enabled {
                color
            } else {
                blend(color, face, 0.45)
            },
        );
        if quick {
            quick_cap
        } else {
            region(rc.left() + 5.0, rc.top(), rc.width() - 37.0, rc.height())
        }
    } else {
        rc.shrink2(vec2(6.0, 0.0))
    };
    if ar_quick || compact_quick {
        label(ui, cap, s, 15.0, true, text_ink, false);
    } else if quick {
        let p = ui.painter_at(cap);
        winui::text_at(
            &p,
            font(15.0, true),
            cap.left(),
            cap.center().y + 5.0,
            s,
            text_ink,
        );
    } else {
        label(
            ui,
            cap,
            s,
            if rc.height() >= 43.0 { 15.0 } else { 13.0 },
            true,
            text_ink,
            true,
        );
    }
    if compact_quick {
        resp.on_hover_text(s)
    } else {
        resp
    }
}
#[derive(Clone, Copy)]
pub(crate) enum Glyph {
    Play,
    Pause,
    Check,
    Download,
    Folder,
    Trash,
    More,
    Settings,
    Help,
    Info,
    Clock,
    List,
    Chart,
    Star,
    Link,
    Alert,
}
fn blend(a: C, b: C, n: f32) -> C {
    let m = |x: u8, y: u8| (f32::from(x) * (1.0 - n) + f32::from(y) * n).round() as u8;
    C::from_rgb(m(a.r(), b.r()), m(a.g(), b.g()), m(a.b(), b.b()))
}
pub(crate) fn glyph(p: &egui::Painter, center: egui::Pos2, size: f32, kind: Glyph, ink: C) {
    let pt = |x, y| center + vec2(x, y) * size;
    let stroke = Stroke::new((size * 0.115).max(1.25), ink);
    let line = |ax, ay, bx, by| {
        p.line_segment([pt(ax, ay), pt(bx, by)], stroke);
    };
    let box_fill = |a, b, c, d, r| {
        p.rect_filled(Rect::from_min_max(pt(a, b), pt(c, d)), r, ink);
    };
    let outline = |r| {
        p.circle_stroke(center, size * r, stroke);
    };
    match kind {
        Glyph::Play => {
            p.add(egui::Shape::convex_polygon(
                vec![pt(-0.28, -0.43), pt(0.40, 0.0), pt(-0.28, 0.43)],
                ink,
                Stroke::NONE,
            ));
        }
        Glyph::Pause => {
            box_fill(-0.32, -0.43, -0.10, 0.43, 2);
            box_fill(0.10, -0.43, 0.32, 0.43, 2);
        }
        Glyph::Check => {
            line(-0.28, 0.0, -0.08, 0.23);
            line(-0.08, 0.23, 0.33, -0.23);
        }
        Glyph::Download => {
            line(0.0, -0.44, 0.0, 0.18);
            line(-0.26, -0.08, 0.0, 0.18);
            line(0.0, 0.18, 0.26, -0.08);
            line(-0.42, 0.38, 0.42, 0.38);
        }
        Glyph::Folder => {
            box_fill(-0.46, -0.38, -0.03, 0.10, 2);
            box_fill(-0.46, -0.25, 0.46, 0.36, 2);
        }
        Glyph::Trash => {
            line(-0.42, -0.28, 0.42, -0.28);
            line(-0.15, -0.43, 0.15, -0.43);
            line(-0.31, -0.21, -0.24, 0.41);
            line(0.31, -0.21, 0.24, 0.41);
            line(-0.24, 0.41, 0.24, 0.41);
            line(0.0, -0.17, 0.0, 0.24);
        }
        Glyph::More => {
            for x in [-0.37, 0.0, 0.37] {
                p.circle_filled(pt(x, 0.0), size * 0.095, ink);
            }
        }
        Glyph::Settings => {
            outline(0.26);
            for i in 0..8 {
                let angle = i as f32 * std::f32::consts::FRAC_PI_4;
                let (y, x) = angle.sin_cos();
                line(x * 0.30, y * 0.30, x * 0.47, y * 0.47);
            }
        }
        Glyph::Help => {
            outline(0.45);
            let f = font(size * 0.76, true);
            let w = winui::text_width_font(p, f.clone(), "?");
            winui::text_at(p, f, center.x - w / 2.0, center.y + size * 0.27, "?", ink);
        }
        Glyph::Info => {
            outline(0.45);
            p.circle_filled(pt(0.0, -0.21), size * 0.067, ink);
            line(0.0, -0.01, 0.0, 0.26);
        }
        Glyph::Clock => {
            outline(0.43);
            line(0.0, -0.24, 0.0, 0.02);
            line(0.0, 0.02, 0.18, 0.13);
        }
        Glyph::List => {
            for y in [-0.29, 0.0, 0.29] {
                p.circle_filled(pt(-0.35, y), size * 0.075, ink);
                line(-0.17, y, 0.43, y);
            }
        }
        Glyph::Chart => {
            box_fill(-0.42, 0.04, -0.24, 0.41, 1);
            box_fill(-0.1, -0.13, 0.1, 0.41, 1);
            box_fill(0.24, -0.39, 0.42, 0.41, 1);
        }
        Glyph::Link => {
            let a = pt(-0.17, 0.17);
            let b = pt(0.17, -0.17);
            let r = size * 0.23;
            p.circle_stroke(a, r, stroke);
            p.circle_stroke(b, r, stroke);
            line(-0.12, 0.12, 0.12, -0.12);
        }
        Glyph::Star => {
            let points = (0..10)
                .map(|i| {
                    let angle =
                        i as f32 * std::f32::consts::TAU / 10.0 - std::f32::consts::FRAC_PI_2;
                    let r = if i % 2 == 0 { 0.52 } else { 0.24 };
                    pt(angle.cos() * r, angle.sin() * r)
                })
                .collect::<Vec<_>>();
            let mut mesh = egui::Mesh::default();
            mesh.colored_vertex(center, ink);
            for q in points {
                mesh.colored_vertex(q, ink);
            }
            for i in 1..=10 {
                mesh.add_triangle(0, i, i % 10 + 1);
            }
            p.add(egui::Shape::mesh(mesh));
        }
        Glyph::Alert => {
            line(0.0, -0.37, 0.0, 0.08);
            p.circle_filled(pt(0.0, 0.32), size * 0.08, ink);
        }
    };
}
fn download_mark(p: &egui::Painter, center: egui::Pos2, size: f32) {
    let at = |x, y| center + vec2(x, y) * size;
    let fill = |points: &[(f32, f32)], color| {
        p.add(egui::Shape::convex_polygon(
            points.iter().map(|&(x, y)| at(x, y)).collect(),
            color,
            Stroke::NONE,
        ));
    };
    let line = |x0, y0, x1, y1, ink| {
        p.line_segment([at(x0, y0), at(x1, y1)], Stroke::new(size * 0.135, ink));
    };
    // Two simple facets make the bolt, with an open receiving cradle underneath.
    let rim = C::from_rgb(21, 134, 252);
    let deep = C::from_rgb(19, 89, 206);
    line(-0.39, 0.18, -0.39, 0.33, deep);
    line(-0.39, 0.33, 0.0, 0.62, rim);
    line(0.0, 0.62, 0.39, 0.33, rim);
    line(0.39, 0.33, 0.39, 0.18, deep);
    fill(
        &[(-0.28, 0.01), (-0.02, -0.44), (0.24, -0.56), (0.08, 0.01)],
        rim,
    );
    fill(
        &[
            (0.04, -0.38),
            (0.24, -0.56),
            (0.07, -0.09),
            (0.28, -0.09),
            (-0.16, 0.43),
            (-0.02, 0.06),
            (-0.28, 0.06),
        ],
        C::from_rgb(94, 181, 255),
    );
    fill(
        &[(-0.16, 0.43), (-0.02, 0.06), (0.28, -0.09)],
        C::from_rgb(54, 149, 250),
    );
}

fn original_rocket(p: &egui::Painter, center: egui::Pos2, size: f32) {
    let edge = std::f32::consts::FRAC_1_SQRT_2;
    let axis = vec2(edge, -edge) * size;
    let normal = vec2(edge, edge) * size;
    let at = |u, v| center + axis * u + normal * v;
    let part = |pts: &[(f32, f32)], color| {
        p.add(egui::Shape::convex_polygon(
            pts.iter().map(|&(x, y)| at(x, y)).collect(),
            color,
            Stroke::NONE,
        ));
    };
    // A stylized SDM courier: broad blue companion fins, a white shell and a single window.
    part(
        &[
            (-0.66, 0.0),
            (-0.83, -0.12),
            (-0.48, -0.17),
            (-0.36, 0.0),
            (-0.48, 0.17),
            (-0.83, 0.12),
        ],
        C::from_rgb(255, 157, 28),
    );
    part(
        &[(-0.76, 0.0), (-0.42, -0.09), (-0.42, 0.09)],
        C::from_rgb(255, 221, 111),
    );
    part(
        &[
            (-0.55, -0.33),
            (-0.40, -0.15),
            (-0.19, -0.105),
            (-0.09, -0.32),
            (-0.23, -0.40),
        ],
        C::from_rgb(40, 109, 217),
    );
    part(
        &[
            (-0.55, 0.33),
            (-0.40, 0.15),
            (-0.19, 0.105),
            (-0.09, 0.32),
            (-0.23, 0.40),
        ],
        C::from_rgb(26, 75, 161),
    );
    part(
        &[
            (-0.49, -0.125),
            (-0.32, -0.205),
            (0.12, -0.205),
            (0.36, -0.155),
            (0.59, 0.0),
            (0.36, 0.155),
            (0.12, 0.205),
            (-0.32, 0.205),
            (-0.49, 0.125),
        ],
        C::from_rgb(215, 233, 255),
    );
    part(
        &[
            (-0.35, -0.174),
            (0.11, -0.187),
            (0.34, -0.138),
            (0.57, -0.006),
            (-0.35, -0.018),
        ],
        C::from_rgb(245, 251, 255),
    );
    part(
        &[
            (0.31, -0.156),
            (0.43, -0.123),
            (0.59, 0.0),
            (0.43, 0.123),
            (0.31, 0.156),
        ],
        C::from_rgb(44, 105, 210),
    );
    part(
        &[
            (-0.48, -0.126),
            (-0.33, -0.191),
            (-0.35, 0.185),
            (-0.48, 0.126),
        ],
        C::from_rgb(67, 121, 202),
    );
    p.circle_filled(at(0.06, 0.0), size * 0.13, C::from_rgb(107, 153, 220));
    p.circle_filled(at(0.06, 0.0), size * 0.102, C::from_rgb(16, 55, 118));
    p.circle_filled(at(0.085, -0.032), size * 0.023, C::from_rgb(168, 214, 255));
}
fn sudan_flag(p: &egui::Painter, flag: Rect) {
    let mut mesh = egui::Mesh::default();
    let at = |x: f32, y: f32| {
        pos2(
            flag.left() + x * flag.width(),
            flag.top() + y * flag.height(),
        )
    };
    // The hoist slopes down to the right; the ribbon arcs rise and flatten at the fly.
    let rise = |u: f32| 0.29 * (u * std::f32::consts::FRAC_PI_2).sin();
    let y = |u: f32, t: f32| 0.265 + 0.72 * t - rise(u);
    const COLUMNS: u32 = 36;
    const SLICES: u32 = 32;
    let colors = [C::from_rgb(228, 30, 51), C::WHITE, C::from_rgb(20, 25, 32)];
    let tips = [0.924, 0.919, 0.967, 1.0];
    let insets = [0.046, 0.063, 0.052];
    let mut outline = Vec::new();
    let edge_width = (1.65 / (flag.height() * 0.24 * p.pixels_per_point())).min(0.18);
    for (band, color) in colors.into_iter().enumerate() {
        let start = mesh.vertices.len() as u32;
        let point = |u: f32, v: f32| {
            let t = (band as f32 + v) / 3.0;
            // Smooth shoulders and a rounded bottom rather than a V-shaped cut.
            let half = if v < 0.52 { v / 0.52 } else { (1.0 - v) / 0.48 };
            let rounded = half * half * (3.0 - 2.0 * half);
            let fly = tips[band] + (tips[band + 1] - tips[band]) * v - insets[band] * rounded;
            let x = 0.105 * t * (1.0 - u) + fly * u;
            at(x, y(u, t))
        };
        let shade = |u: f32, v: f32| {
            // Graduate the actual color joints over roughly one physical pixel, fading
            // the joint blend near the separate fly tips to keep their colors distinct.
            let weight = ((1.0 - u) / 0.10).clamp(0.0, 1.0);
            let ink = if band > 0 && v < edge_width {
                blend(
                    color,
                    colors[band - 1],
                    0.5 * weight * (1.0 - v / edge_width),
                )
            } else if band < 2 && 1.0 - v < edge_width {
                blend(
                    color,
                    colors[band + 1],
                    0.5 * weight * (1.0 - (1.0 - v) / edge_width),
                )
            } else {
                color
            };
            blend(ink, C::from_rgb(59, 68, 84), 0.10 * (1.0 - u))
        };
        if band == 0 {
            for i in 0..COLUMNS {
                let u = i as f32 / COLUMNS as f32;
                outline.push((point(u, 0.0), shade(u, 0.0)));
            }
        }
        for j in 0..SLICES {
            outline.push((point(1.0, j as f32 / SLICES as f32), color));
        }
        if band == 2 {
            for i in (0..=COLUMNS).rev() {
                let u = i as f32 / COLUMNS as f32;
                outline.push((point(u, 1.0), shade(u, 1.0)));
            }
        }
        for j in 0..=SLICES {
            let v = j as f32 / SLICES as f32;
            for i in 0..=COLUMNS {
                let u = i as f32 / COLUMNS as f32;
                mesh.colored_vertex(point(u, v), shade(u, v));
                if i > 0 && j > 0 {
                    let n = start + j * (COLUMNS + 1) + i;
                    mesh.add_triangle(n - COLUMNS - 2, n - 1, n - COLUMNS - 1);
                    mesh.add_triangle(n - COLUMNS - 1, n - 1, n);
                }
            }
        }
    }
    // egui does not add a feather to raw meshes. Add a single transparent perimeter,
    // so there are no transparent seams between ribbon colors.
    let start = mesh.vertices.len() as u32;
    let n = outline.len();
    let normal = |a: egui::Pos2, b: egui::Pos2| {
        let d = (b - a).normalized();
        egui::vec2(d.y, -d.x)
    };
    let feather = 1.0 / p.pixels_per_point();
    for i in 0..n {
        let (pos, color) = outline[i];
        let a = normal(outline[(i + n - 1) % n].0, pos);
        let b = normal(pos, outline[(i + 1) % n].0);
        let d = (a + b).normalized();
        let outer = pos + d * (feather / d.dot(b).max(0.6));
        mesh.colored_vertex(pos, color);
        mesh.colored_vertex(outer, C::TRANSPARENT);
    }
    for i in 0..n as u32 {
        let a = start + i * 2;
        let b = start + ((i + 1) % n as u32) * 2;
        mesh.add_triangle(a, a + 1, b);
        mesh.add_triangle(b, a + 1, b + 1);
    }
    p.add(egui::Shape::mesh(mesh));
    p.add(egui::Shape::convex_polygon(
        vec![
            at(0.0, y(0.0, 0.0)),
            at(0.105, y(0.0, 1.0)),
            at(0.318, 0.53),
        ],
        C::from_rgb(13, 125, 67),
        Stroke::NONE,
    ));
}

pub(super) const ARABIC_CAPTION_H: f32 = 42.0;

/// The prototype's Arabic caption. Window operations remain the platform's own.
pub(super) fn arabic_caption(
    ui: &mut Ui,
    full: Rect,
    native_max: (bool, bool),
    client_drag: bool,
) -> [Rect; 3] {
    let ctx = ui.ctx().clone();
    let active = ctx.input(|i| i.viewport().focused) != Some(false);
    let maximized = ctx.input(|i| i.viewport().maximized) == Some(true);
    let bar = region(full.left(), full.top(), full.width(), ARABIC_CAPTION_H);
    let p = ui.painter_at(bar);
    let top = if active {
        C::from_rgb(16, 57, 119)
    } else {
        C::from_rgb(28, 58, 104)
    };
    winui::fill_shaded(&p, bar, 0.0, &[(0.0, top), (1.0, C::from_rgb(15, 60, 128))]);
    let ink = if active {
        C::WHITE
    } else {
        C::from_rgb(214, 228, 250)
    };
    let zone = region(bar.left() + 6.0, bar.top(), 53.0, bar.height());
    let controls = [
        zone,
        zone.translate(vec2(55.0, 0.0)),
        zone.translate(vec2(110.0, 0.0)),
    ];
    for (i, rc) in controls.iter().copied().enumerate() {
        let (id, name) = match i {
            0 => ("close", "إغلاق"),
            1 if maximized => ("maximize", "استعادة"),
            1 => ("maximize", "تكبير"),
            _ => ("minimize", "تصغير"),
        };
        let response = ui.interact(
            rc,
            ui.make_persistent_id(("sdm-ar-caption", id)),
            Sense::click(),
        );
        winui::expose(&response, egui::Role::Button, name, true, None);
        if response.has_focus() {
            p.rect_stroke(
                rc.shrink(3.0),
                4,
                Stroke::new(1.0, PALE),
                StrokeKind::Inside,
            );
        }
        let hot = response.hovered() || (i == 1 && native_max.0);
        let pressed = response.is_pointer_button_down_on() || (i == 1 && native_max.1);
        if hot || pressed {
            let tint = if i == 0 {
                C::from_rgb(183, 41, 63)
            } else {
                C::from_rgb(39, 95, 169)
            };
            p.rect_filled(
                rc.shrink(2.0),
                4,
                if pressed {
                    tint.gamma_multiply(0.85)
                } else {
                    tint
                },
            );
        }
        let c = rc.center();
        let pen = Stroke::new(1.55, ink);
        let pts = |x, y| c + vec2(x, y);
        match i {
            0 => {
                p.line_segment([pts(-6.5, -6.5), pts(6.5, 6.5)], pen);
                p.line_segment([pts(6.5, -6.5), pts(-6.5, 6.5)], pen);
            }
            1 if maximized => {
                p.line(
                    [pts(-3.5, -6.5), pts(6.5, -6.5), pts(6.5, 3.5)].to_vec(),
                    pen,
                );
                p.rect_stroke(
                    Rect::from_min_max(pts(-6.5, -3.5), pts(3.5, 6.5)),
                    0,
                    pen,
                    StrokeKind::Inside,
                );
            }
            1 => {
                p.rect_stroke(
                    Rect::from_center_size(c, vec2(14.0, 14.0)),
                    0,
                    pen,
                    StrokeKind::Inside,
                );
            }
            _ => {
                p.line_segment([pts(-7.0, 0.0), pts(7.0, 0.0)], pen);
            }
        }
        if response.on_hover_text(name).clicked() {
            ctx.send_viewport_cmd(match i {
                // Use the normal close request, including the existing keep-running/tray policy.
                0 => egui::ViewportCommand::Close,
                1 => egui::ViewportCommand::Maximized(!maximized),
                _ => egui::ViewportCommand::Minimized(true),
            });
        }
    }
    let brand = Rect::from_center_size(pos2(bar.right() - 24.0, bar.center().y), vec2(22.0, 22.0));
    egui::Image::new(egui::include_image!("../../assets/icons/app/mdm-32.png")).paint_at(ui, brand);
    let title = region(
        controls[2].right() + 8.0,
        bar.top(),
        (brand.left() - controls[2].right() - 19.0).max(0.0),
        bar.height(),
    );
    label(ui, title, "منزّل سودان", 17.0, true, ink, false);
    if client_drag {
        // Only for local testing on non-Windows; Win32 owns moving, sizing and system menu on Windows.
        let drag = ui.interact(
            Rect::from_min_max(pos2(controls[2].right(), bar.top()), bar.max),
            ui.make_persistent_id("sdm-ar-caption-drag"),
            Sense::click_and_drag(),
        );
        if drag.double_clicked() {
            ctx.send_viewport_cmd(egui::ViewportCommand::Maximized(!maximized));
        } else if drag.drag_started() {
            ctx.send_viewport_cmd(egui::ViewportCommand::StartDrag);
        }
    }
    controls
}

fn icon_button(ui: &Ui, rc: Rect, id: &'static str, name: &str, icon: Glyph) -> Response {
    let resp = ui.interact(
        rc,
        ui.make_persistent_id(("reference-icon", id)),
        Sense::click(),
    );
    winui::expose(&resp, egui::Role::Button, name, true, None);
    let color = if resp.hovered() || resp.has_focus() {
        C::WHITE
    } else {
        PALE
    };
    if resp.hovered() || resp.has_focus() {
        ui.painter()
            .circle_filled(rc.center(), rc.width() * 0.46, BLUE);
    }
    glyph(ui.painter(), rc.center(), 23.0, icon, color);
    resp.on_hover_text(name)
}
fn stat(ui: &Ui, rc: Rect, title: &str, value: &str, icon: Glyph, ink: C) {
    glyph(
        ui.painter(),
        pos2(rc.center().x, rc.top() + 9.0),
        17.0,
        icon,
        ink,
    );
    label(
        ui,
        region(rc.left() + 3.0, rc.top() + 19.0, rc.width() - 6.0, 23.0),
        value,
        20.0,
        true,
        INK,
        true,
    );
    label(
        ui,
        region(rc.left() + 3.0, rc.top() + 45.0, rc.width() - 6.0, 18.0),
        title,
        11.0,
        false,
        MUTED,
        true,
    );
}

impl App {
    pub(super) fn reference_hero(&mut self, ui: &mut Ui, full: Rect) -> Option<(Cmd, Option<u64>)> {
        let x = full.left();
        let y = full.top();
        let w = full.width();
        ui.painter()
            .rect_filled(full, 0, C::from_rgb(239, 245, 255));
        let hero = region(x, y, w, hero_height(full));
        let p = ui.painter_at(hero);
        winui::fill_shaded(
            &p,
            hero,
            0.0,
            &[(0.0, NAVY), (0.58, C::from_rgb(14, 72, 153)), (1.0, BLUE)],
        );
        let ribbon = |base: f32, rise: f32, thickness: f32, color: C| {
            let mut m = egui::Mesh::default();
            for i in 0..=56 {
                let t = i as f32 / 56.0;
                let curve = (t * 6.3 - 0.5).sin() * 11.0 + base - rise * t * t;
                m.colored_vertex(pos2(x + w * t, y + curve), color);
                m.colored_vertex(
                    pos2(x + w * t, y + curve + thickness * (0.65 + 0.35 * t)),
                    color.gamma_multiply(0.12),
                );
                if i > 0 {
                    let n = 2 * i;
                    m.add_triangle(n - 2, n - 1, n);
                    m.add_triangle(n, n - 1, n + 1);
                }
            }
            p.add(egui::Shape::mesh(m));
        };
        ribbon(
            70.0,
            83.0,
            34.0,
            C::from_rgba_unmultiplied(16, 102, 214, 168),
        );
        ribbon(
            106.0,
            129.0,
            26.0,
            C::from_rgba_unmultiplied(27, 166, 255, 178),
        );
        ribbon(
            91.0,
            29.0,
            35.0,
            C::from_rgba_unmultiplied(14, 101, 224, 160),
        );
        let brand_x = full.right() - if wide(full) { 189.0 } else { 175.0 };
        download_mark(
            &p,
            pos2(full.right() - 53.0, y + hero.height() * 0.48),
            if wide(full) { 62.0 } else { 51.0 },
        );
        label(
            ui,
            region(brand_x, y + hero.height() * 0.14, 105.0, 46.0),
            "SDM",
            39.0,
            true,
            C::WHITE,
            true,
        );
        label(
            ui,
            region(brand_x - 19.0, y + hero.height() * 0.60, 142.0, 22.0),
            word("Fast, reliable downloads", "مدير تنزيلات سريع وموثوق"),
            10.5,
            true,
            PALE,
            true,
        );
        p.line_segment(
            [
                pos2(brand_x - 10.0, y + 22.0),
                pos2(brand_x - 10.0, y + 72.0),
            ],
            Stroke::new(1.0, PALE),
        );
        let brand_edge = brand_x - if wide(full) { 102.0 } else { 28.0 };
        let entry_x = x + if w >= 815.0 { w * 0.215 } else { 151.0 };
        let add_width = if wide(full) {
            185.0
        } else if w >= 815.0 {
            135.0
        } else {
            105.0
        };
        let bar = region(
            entry_x,
            y + hero.height() * 0.26,
            brand_edge - entry_x,
            if wide(full) { 50.0 } else { 44.0 },
        );
        p.rect_filled(bar.expand(4.0), 28, C::from_rgb(46, 129, 231));
        p.rect_filled(bar, 24, PAPER);
        let add = region(entry_x, bar.top(), add_width, bar.height());
        let entry = region(
            add.right() + 18.0,
            bar.top() + 7.0,
            bar.right() - add.right() - 60.0,
            30.0,
        );
        glyph(
            &p,
            pos2(bar.right() - 18.0, bar.center().y),
            17.0,
            Glyph::Link,
            NAVY,
        );
        let click_add = button(
            ui,
            add,
            "add",
            word("Add URL", "بدء التنزيل"),
            BLUE,
            C::WHITE,
            self.add_url.is_none(),
        )
        .clicked();
        let hint = word("Paste a download link", "أدخل رابط الملف المراد تنزيله");
        let field = ui.put(
            entry,
            egui::TextEdit::singleline(&mut self.reference.address)
                .id(Id::unique("reference-url"))
                .desired_width(entry.width())
                .font(font(14.0, false))
                .text_color(INK)
                .frame(egui::Frame::NONE),
        );
        if self.reference.address.is_empty() && !field.has_focus() {
            label(ui, entry, hint, 13.0, false, MUTED, false);
        }
        winui::expose(&field, egui::Role::TextInput, hint, true, None);
        if field.has_focus() {
            p.rect_stroke(bar, 11, Stroke::new(2.0, PALE), StrokeKind::Inside);
        }
        let enter = field.lost_focus() && ui.input(|i| i.key_pressed(egui::Key::Enter));
        if (click_add || enter) && self.add_url.is_none() {
            if self.reference.address.trim().is_empty() {
                return Some((Cmd::AddUrl, None));
            }
            // Let the normal Add URL dialog validate, offer auth, then route or confirm. This
            // surface does not start a transfer, parse a duplicate, or drop browser metadata.
            self.add_url = Some(super::AddUrl::with_address(
                std::mem::take(&mut self.reference.address),
                &self.settings.url_history,
            ));
        }
        for (i, (id, title, cmd, glyph)) in [
            (
                "settings",
                word("Options", "إعدادات البرنامج"),
                Cmd::Options,
                Glyph::Settings,
            ),
            (
                "help",
                word("Keyboard shortcuts", "اختصارات لوحة المفاتيح"),
                Cmd::Shortcuts,
                Glyph::Help,
            ),
            (
                "information",
                word("About SDM", "حول SDM"),
                Cmd::About,
                Glyph::Info,
            ),
        ]
        .into_iter()
        .enumerate()
        {
            let step = if wide(full) { 55.0 } else { 42.0 };
            let r = region(
                x + if wide(full) { 29.0 } else { 18.0 } + i as f32 * step,
                y + hero.height() * 0.31,
                35.0,
                35.0,
            );
            if icon_button(ui, r, id, title, glyph).clicked() {
                return Some((cmd, None));
            }
        }
        None
    }

    pub(super) fn reference_toolbar(
        &mut self,
        ui: &mut Ui,
        full: Rect,
        resume: bool,
        stop: bool,
        delete: bool,
    ) -> Option<(Cmd, Option<u64>)> {
        let body = table_physical(full);
        let open = self
            .selected_item()
            .filter(|it| it.status == Status::Complete)
            .map(|it| it.id);
        // Keep the same physical action sequence, anchored at the reading edge.
        let actions = [
            (
                "resume",
                word("Resume", "استئناف"),
                Cmd::Resume,
                None,
                resume,
                BLUE,
            ),
            (
                "stop",
                word("Stop", "إيقاف"),
                Cmd::Stop,
                None,
                stop,
                C::from_rgb(11, 104, 65),
            ),
            (
                "delete",
                word("Delete", "حذف"),
                Cmd::Remove,
                None,
                delete,
                C::from_rgb(157, 42, 63),
            ),
            (
                "open",
                word("Open file", "فتح الملف"),
                Cmd::Open,
                open,
                open.is_some(),
                INK,
            ),
            ("more", word("More", "المزيد"), Cmd::None, None, true, INK),
        ];
        let ar = code() == "ar";
        let show_columns = body.width() >= 625.0;
        let reserve = if ar && show_columns { 46.0 } else { 0.0 };
        let bw =
            ((body.width() - 28.0 - reserve) / 5.0).min(if wide(full) { 120.0 } else { 107.0 });
        let actions =
            (0..actions.len()).map(|i| (i, actions[if ar { actions.len() - 1 - i } else { i }]));
        for (i, (id, s, cmd, target, enabled, ink)) in actions {
            let left = if ar {
                body.right() - bw - i as f32 * (bw + 7.0)
            } else {
                body.left() + i as f32 * (bw + 7.0)
            };
            let rc = region(
                left,
                content_top(full) + if wide(full) { 1.0 } else { 6.0 },
                bw,
                if wide(full) { 45.0 } else { 36.0 },
            );
            if button(ui, rc, id, s, SOFT, ink, enabled).clicked() {
                if id == "more" {
                    let x = if rtl() { rc.right() } else { rc.left() };
                    self.open_popup(Popup::ReferenceMore, pos2(x, rc.bottom() + 2.0));
                    return None;
                }
                return Some((cmd, target));
            }
        }
        if show_columns {
            let x = if ar {
                body.left() + 2.0
            } else {
                body.right() - 39.0
            };
            let rc = region(x, content_top(full) + 7.0, 37.0, 34.0);
            let title = word("Download columns", "أعمدة التنزيلات");
            let resp = ui.interact(
                rc,
                ui.make_persistent_id("reference-columns"),
                Sense::click(),
            );
            winui::expose(&resp, egui::Role::Button, title, true, None);
            ui.painter().rect_filled(
                rc,
                9,
                if resp.hovered() || resp.has_focus() {
                    NAVY
                } else {
                    BLUE
                },
            );
            glyph(ui.painter(), rc.center(), 18.0, Glyph::List, C::WHITE);
            if resp.on_hover_text(title).clicked() {
                self.open_popup(
                    Popup::Columns,
                    pos2(
                        if rtl() { rc.right() } else { rc.left() },
                        rc.bottom() + 2.0,
                    ),
                );
            }
        }
        None
    }

    pub(super) fn reference_sidebar(&mut self, ui: &mut Ui, full: Rect) -> Option<Cmd> {
        let w = side(full);
        let x = if code() == "ar" {
            full.right() - GAP - w
        } else {
            full.left() + GAP
        };
        let y = content_top(full) + 8.0;
        let bottom = full.bottom() - footer_h(full) - GAP;
        winui::fill_shaded(
            ui.painter(),
            region(x, y, w, bottom - y),
            10.0,
            &[
                (0.0, C::from_rgb(241, 246, 255)),
                (0.47, C::from_rgb(234, 239, 252)),
                (1.0, SOFT),
            ],
        );
        let filters = [
            ("all", word("All downloads", "جميع التنزيلات"), Filter::All),
            ("active", word("Downloading", "قيد التنزيل"), Filter::Active),
            ("complete", word("Complete", "مكتملة"), Filter::Complete),
            ("paused", word("Paused", "متوقفة"), Filter::Paused),
        ];
        let mut counts = [0_u64; 4];
        for it in &self.items {
            counts[0] += 1;
            match it.status {
                Status::Downloading => counts[1] += 1,
                Status::Complete => counts[2] += 1,
                Status::Stopped => counts[3] += 1,
                _ => {}
            }
        }
        let step = if wide(full) {
            46.0
        } else if cards(full) {
            38.0
        } else {
            29.0
        };
        for (i, (id, s, f)) in filters.into_iter().enumerate() {
            let rc = region(x + 5.0, y + 6.0 + i as f32 * step, w - 10.0, step - 3.0);
            let on = self.reference.filter == f && self.view == View::All;
            let fill = if on { PALE } else { C::TRANSPARENT };
            let (c, cap, count) = filter_lanes(rc, rtl(), f != Filter::All);
            let resp = ui.interact(
                rc,
                ui.make_persistent_id(("reference-filter", id)),
                Sense::click(),
            );
            winui::expose(&resp, egui::Role::Button, s, true, None);
            ui.painter()
                .rect_filled(rc, 7, if resp.hovered() { PALE } else { fill });
            if resp.has_focus() {
                ui.painter()
                    .rect_stroke(rc, 7, Stroke::new(2.0, BLUE), StrokeKind::Inside);
            }
            label(
                ui,
                cap,
                s,
                if wide(full) { 17.0 } else { 13.0 },
                true,
                if on { NAVY } else { INK },
                false,
            );
            let (symbol, tone, badge) = match f {
                Filter::All => (Glyph::List, BLUE, C::from_rgb(213, 226, 252)),
                Filter::Active => (Glyph::Play, BLUE, C::from_rgb(212, 222, 246)),
                Filter::Complete => (
                    Glyph::Check,
                    C::from_rgb(12, 145, 69),
                    C::from_rgb(198, 237, 216),
                ),
                Filter::Paused => (
                    Glyph::Pause,
                    C::from_rgb(219, 136, 26),
                    C::from_rgb(215, 222, 243),
                ),
            };
            if f == Filter::Complete {
                ui.painter().circle_filled(c, 8.0, tone);
                glyph(ui.painter(), c, 12.0, symbol, C::WHITE);
            } else if f != Filter::All {
                glyph(ui.painter(), c, 16.0, symbol, tone);
            }
            ui.painter().circle_filled(
                count,
                if wide(full) { 13.0 } else { 11.0 },
                if on { BLUE } else { badge },
            );
            label(
                ui,
                region(count.x - 9.0, rc.top(), 18.0, rc.height()),
                &integer(counts[i]),
                10.0,
                true,
                if on { C::WHITE } else { INK },
                true,
            );
            let resp = if rc.width() < SIDEBAR_COMPACT_ROW {
                resp.on_hover_text(s)
            } else {
                resp
            };
            if resp.clicked() {
                self.view = View::All;
                self.reference.filter = f;
                self.list.set_keys(true);
                resp.surrender_focus();
            }
        }
        let below = y + 6.0 + 4.0 * step;
        if below + 129.0 < bottom {
            let p = ui.painter();
            p.line_segment(
                [pos2(x + 10.0, below + 4.0), pos2(x + w - 10.0, below + 4.0)],
                Stroke::new(1.0, LINE),
            );
            label(
                ui,
                region(x + 13.0, below + 12.0, w - 63.0, 22.0),
                word("Quick links", "الخيارات السريعة"),
                if wide(full) { 15.0 } else { 12.0 },
                true,
                MUTED,
                false,
            );
            glyph(
                p,
                pos2(x + w - 27.0, below + 22.0),
                17.0,
                Glyph::Star,
                MUTED,
            );
            p.line_segment(
                [
                    pos2(x + 10.0, below + 37.0),
                    pos2(x + w - 10.0, below + 37.0),
                ],
                Stroke::new(1.0, LINE),
            );
            for (i, (id, s, cmd)) in [
                ("schedule", word("Scheduler", "الجدولة"), Cmd::Scheduler),
                (
                    "sidebar-options",
                    word("Options", "الإعدادات"),
                    Cmd::Options,
                ),
                ("about", word("About SDM", "حول SDM"), Cmd::About),
            ]
            .into_iter()
            .enumerate()
            {
                if button(
                    ui,
                    region(x + 7.0, below + 39.0 + i as f32 * 30.0, w - 14.0, 28.0),
                    id,
                    s,
                    C::TRANSPARENT,
                    INK,
                    true,
                )
                .clicked()
                {
                    return Some(cmd);
                }
            }
        }
        if below + 216.0 < bottom {
            let height = if wide(full) { 126.0 } else { 100.0 };
            let card = region(x + 3.0, bottom - height - 5.0, w - 6.0, height);
            winui::fill_shaded(
                ui.painter(),
                card,
                9.0,
                &[
                    (0.0, C::from_rgb(216, 231, 253)),
                    (1.0, C::from_rgb(195, 216, 250)),
                ],
            );
            let width = if wide(full) { 78.0 } else { 68.0 };
            let flag = region(
                card.center().x - width / 2.0,
                card.top() + 17.0,
                width,
                width * 0.455,
            );
            sudan_flag(ui.painter(), flag);
            let title = word("Sudan Download Manager", "منزّل سودان");
            let title_top = card.top() + if wide(full) { 58.0 } else { 48.0 };
            let title_left = card.left() + 5.0;
            let title_width = card.width() - 10.0;
            let title_rect = region(title_left, title_top, title_width, 27.0);
            let title_painter = ui.painter_at(title_rect);
            if title == "Sudan Download Manager"
                && winui::text_width_font(&title_painter, font(12.0, true), title) > title_width
            {
                for (index, line) in ["Sudan Download", "Manager"].into_iter().enumerate() {
                    label(ui, region(title_left, title_top + index as f32 * 13.0, title_width, 13.0),
                        line, 12.0, true, NAVY, true);
                }
            } else {
                label(ui, title_rect, title, if code() == "ar" { 19.0 } else { 14.0 }, true, NAVY, true);
            }
            label(
                ui,
                region(
                    card.left() + 6.0,
                    card.top() + if wide(full) { 94.0 } else { 76.0 },
                    card.width() - 12.0,
                    16.0,
                ),
                word("A better download experience", "معًا نحو تجربة أفضل"),
                11.0,
                false,
                NAVY,
                true,
            );
        }
        None
    }

    pub(super) fn reference_empty(&self, ui: &mut Ui, body: Rect) -> Option<Cmd> {
        let rc = winui::rect(body);
        let any = !self.items.is_empty();
        let filtered = self.list.filters.iter().any(Option::is_some) && !self.view_ids().is_empty();
        let (msg, action, cmd) = if filtered {
            (
                word("No downloads match the filters", "لا تنزيلات تطابق التصفية"),
                word("Clear all filters", "مسح عوامل التصفية"),
                Cmd::ClearFilters,
            )
        } else if any {
            (
                word("No downloads here", "لا تنزيلات في هذا العرض"),
                word("Show all downloads", "عرض كل التنزيلات"),
                Cmd::ShowAll,
            )
        } else {
            (
                word("No downloads yet", "لا تنزيلات حتى الآن"),
                word("Add URL", "إضافة رابط"),
                Cmd::AddUrl,
            )
        };
        let w = rc.width().min(280.0);
        label(
            ui,
            region(rc.center().x - w / 2.0, rc.center().y - 35.0, w, 25.0),
            msg,
            15.0,
            true,
            INK,
            true,
        );
        if rc.height() >= 78.0 {
            let r = region(rc.center().x - 90.0, rc.center().y + 4.0, 180.0, 29.0);
            if button(ui, r, "empty", action, SOFT, BLUE, true).clicked() {
                return Some(cmd);
            }
        }
        None
    }

    pub(super) fn reference_list_rect(&self, full: Rect) -> Rect {
        // The Arabic pane is on the physical left; English is on the right. Table reading
        // order is mirrored. winui::rect is its own inverse.
        winui::rect(table_physical(full))
    }

    pub(super) fn reference_footer(&mut self, ui: &mut Ui, full: Rect) -> Option<Cmd> {
        let mut result = None;
        let body = table_physical(full);
        let running = self.items.iter().filter(|i| i.live.is_some()).count();
        let speed = self.items.iter().map(|i| i.rate()).sum::<f64>();
        let complete = self
            .items
            .iter()
            .filter(|i| i.status == Status::Complete)
            .count();
        if cards(full) {
            let card_y = body.bottom() + card_gap(full);
            let card_h = card_height(full);
            let w = (body.width() - GAP) * 0.49;
            let promo_w = body.width() - w - GAP;
            let (stats_x, promo_x) = if code() == "ar" {
                (body.left() + promo_w + GAP, body.left())
            } else {
                (body.left(), body.left() + w + GAP)
            };
            let first = region(stats_x, card_y, w, card_h);
            let second = region(promo_x, card_y, promo_w, card_h);
            winui::fill_shaded(
                ui.painter(),
                first,
                9.0,
                &[
                    (0.0, C::from_rgb(233, 239, 253)),
                    (0.38, PAPER),
                    (1.0, C::from_rgb(242, 247, 255)),
                ],
            );
            ui.painter()
                .rect_stroke(first, 9, Stroke::new(1.0, LINE), StrokeKind::Inside);
            label(
                ui,
                region(first.left() + 14.0, card_y + 6.0, w - 88.0, 26.0),
                word("Download overview", "إحصائيات عامة"),
                17.0,
                true,
                INK,
                false,
            );
            glyph(
                ui.painter(),
                pos2(first.right() - 46.0, card_y + 23.0),
                16.0,
                Glyph::Chart,
                BLUE,
            );
            let cells = [
                (
                    word("Total", "إجمالي التنزيلات"),
                    integer(self.items.len() as u64),
                    Glyph::Download,
                    BLUE,
                ),
                (
                    word("Complete", "مكتملة"),
                    integer(complete as u64),
                    Glyph::Check,
                    C::from_rgb(14, 150, 72),
                ),
                (
                    word("Speed", "السرعة الحالية"),
                    compact_rate(speed),
                    Glyph::Download,
                    BLUE,
                ),
                (
                    word("Active", "قيد التنزيل"),
                    integer(running as u64),
                    Glyph::Play,
                    BLUE,
                ),
            ];
            for (i, (title, value, icon, ink)) in cells.iter().enumerate() {
                let slot = w / 4.0;
                let col = if code() == "ar" {
                    cells.len() - 1 - i
                } else {
                    i
                };
                let at = first.left() + slot * col as f32;
                if col > 0 {
                    ui.painter().line_segment(
                        [
                            pos2(at, card_y + card_h * 0.38),
                            pos2(at, card_y + card_h * 0.88),
                        ],
                        Stroke::new(1.0, LINE),
                    );
                }
                stat(
                    ui,
                    region(
                        at,
                        card_y + if wide(full) { 60.0 } else { 40.0 },
                        slot,
                        66.0,
                    ),
                    title,
                    &ltr(value),
                    *icon,
                    *ink,
                );
            }
            let p = ui.painter_at(second);
            winui::fill_shaded(
                &p,
                second,
                9.0,
                &[
                    (0.0, C::from_rgb(202, 224, 255)),
                    (0.46, C::from_rgb(222, 237, 255)),
                    (1.0, C::from_rgb(201, 222, 251)),
                ],
            );
            let glint = C::from_rgba_unmultiplied(250, 253, 255, 56);
            let mark = |x: f32, y: f32| {
                pos2(
                    second.left() + second.width() * x,
                    second.top() + second.height() * y,
                )
            };
            for (a, b) in [(0.21, 0.70), (0.34, 0.82), (0.49, 0.98)] {
                p.add(egui::Shape::convex_polygon(
                    vec![
                        mark(a, 1.0),
                        mark(b, 0.0),
                        mark(b + 0.04, 0.0),
                        mark(a + 0.19, 1.0),
                    ],
                    glint,
                    Stroke::NONE,
                ));
            }
            glyph(
                &p,
                mark(0.21, 0.17),
                13.0,
                Glyph::Star,
                C::from_rgba_unmultiplied(255, 255, 255, 132),
            );
            let c = pos2(second.left() + second.width() * 0.23, second.center().y);
            // Original geometric ornament around the project-owned mark, not reference artwork.
            for (dx, dy, r, opacity) in [
                (-43.0, 43.0, 36.0, 190),
                (-11.0, 48.0, 37.0, 180),
                (28.0, 53.0, 34.0, 170),
                (69.0, 50.0, 32.0, 135),
            ] {
                p.circle_filled(
                    c + vec2(dx, dy),
                    r,
                    C::from_rgba_unmultiplied(247, 251, 255, opacity),
                );
            }
            original_rocket(
                &p,
                c + vec2(14.0, -5.0),
                if wide(full) { 114.0 } else { 86.0 },
            );
            let info = region(
                second.left() + second.width() * 0.54,
                card_y + if wide(full) { 18.0 } else { 9.0 },
                second.width() * 0.44,
                32.0,
            );
            label(
                ui,
                info,
                "SDM",
                if wide(full) { 33.0 } else { 26.0 },
                true,
                BLUE,
                true,
            );
            label(
                ui,
                info.translate(vec2(0.0, if wide(full) { 34.0 } else { 27.0 })),
                word("A better download experience", "تجربة تنزيل أفضل"),
                12.0,
                true,
                NAVY,
                true,
            );
            let link = region(info.center().x - 61.0, second.bottom() - 51.0, 122.0, 36.0);
            if button(
                ui,
                link,
                "learn",
                word("About SDM", "معرفة المزيد"),
                BLUE,
                C::WHITE,
                true,
            )
            .clicked()
            {
                result = Some(Cmd::About);
            }
        }
        let fh = footer_h(full);
        let footer = region(full.left(), full.bottom() - fh, full.width(), fh);
        ui.painter().rect_filled(footer, 0, SOFT);
        let status = if running > 0 {
            word("Downloading", "قيد التنزيل")
        } else {
            word("Ready", "جاهز")
        };
        ui.painter().circle_filled(
            pos2(footer.left() + 16.0, footer.center().y),
            5.0,
            C::from_rgb(16, 133, 79),
        );
        label(
            ui,
            region(footer.left() + 28.0, footer.top(), 126.0, fh),
            status,
            12.0,
            true,
            INK,
            true,
        );
        label(
            ui,
            region(footer.right() - 465.0, footer.top(), 118.0, fh),
            &ltr(&compact_rate(speed)),
            12.0,
            true,
            BLUE,
            true,
        );
        if full.width() >= 850.0 {
            let c = pos2(footer.right() - 477.0, footer.center().y);
            glyph(ui.painter(), c, 16.0, Glyph::Download, BLUE);
        }
        if let Some(bytes) = self.free_space() {
            let free = format!(
                "{}: {}",
                word("Free space", "مساحة القرص المتاحة"),
                ltr(&model::size(bytes))
            );
            label(
                ui,
                region(footer.right() - 252.0, footer.top(), 240.0, fh),
                &free,
                11.0,
                false,
                INK,
                true,
            );
        }
        result
    }
}

pub(crate) fn compact_rate(bps: f64) -> String {
    if !bps.is_finite() || bps <= 0.0 {
        return format!("{} KB/s", integer(0));
    }
    let (value, unit) = if bps >= 1_048_576.0 {
        (bps / 1_048_576.0, "MB/s")
    } else {
        (bps / 1024.0, "KB/s")
    };
    format!("{} {unit}", crate::i18n::decimal(value, 1))
}
pub(crate) fn compact_size(bytes: u64, decimals: usize) -> (String, &'static str) {
    let (scale, unit) = if bytes >= 1_073_741_824 {
        (1_073_741_824.0, "GB")
    } else if bytes >= 1_048_576 {
        (1_048_576.0, "MB")
    } else if bytes >= 1024 {
        (1024.0, "KB")
    } else {
        (1.0, "B")
    };
    (
        crate::i18n::decimal(bytes as f64 / scale, if unit == "B" { 0 } else { decimals }),
        unit,
    )
}

pub(crate) fn progress_fraction(downloaded: u64, size: Option<u64>, complete: bool) -> Option<f64> {
    if complete {
        return Some(1.0);
    }
    size.filter(|&n| n > 0)
        .map(|n| (downloaded as f64 / n as f64).clamp(0.0, 1.0))
}

#[cfg(test)]
mod tests {
    use super::*;
    #[test]
    fn filter_label_clears_icons_and_badges_at_minimum_width() {
        for width in [SIDEBAR_MIN - 10.0, 186.0] {
            let row = region(17.0, 25.0, width, 26.0);
            for mirrored in [false, true] {
                let (icon, text, count) = filter_lanes(row, mirrored, true);
                let (_, all, _) = filter_lanes(row, mirrored, false);
                assert!(text.width() >= 89.0);
                assert!(all.contains_rect(text));
                if mirrored {
                    assert!(count.x + 13.0 < text.left());
                    assert!(text.right() < icon.x - 8.0);
                } else {
                    assert!(icon.x + 8.0 < text.left());
                    assert!(text.right() < count.x - 13.0);
                }
            }
        }
    }
    #[test]
    fn compact_sidebar_leaves_room_for_quick_link_text_and_keeps_wide_lanes() {
        let compact_window = region(0.0, 0.0, 1024.0 / 1.5, 650.0 / 1.5);
        assert_eq!(side(compact_window), SIDEBAR_MIN);
        assert!(table_physical(compact_window).width() > 490.0);
        let row = region(17.0, 25.0, SIDEBAR_MIN - 14.0, 28.0);
        for mirrored in [false, true] {
            let (icon, text) = quick_label_lane(row, mirrored);
            assert_eq!(text.width(), 106.0);
            let gap = if mirrored { icon - text.right() } else { text.left() - icon };
            assert_eq!(gap, 12.0);
        }
        let wide_window = region(0.0, 0.0, 1536.0 / 1.5, 975.0 / 1.5);
        assert_eq!(side(wide_window), wide_window.width() * 0.176);
        let row = region(17.0, 25.0, side(wide_window) - 14.0, 28.0);
        assert_eq!(quick_label_lane(row, false).1.left(), row.left() + 43.0);
        assert_eq!(quick_label_lane(row, true).1.right(), row.right() - 45.0);
    }
    #[test]
    fn rate_formats_idle_without_negative_zero_or_decimals() {
        let expected = format!("{} KB/s", integer(0));
        for input in [0.0, -0.0, -1.0, f64::NAN, f64::INFINITY] {
            assert_eq!(compact_rate(input), expected);
        }
    }
    #[test]
    fn progress_handles_no_total_and_clamps() {
        assert_eq!(progress_fraction(25, Some(100), false), Some(0.25));
        assert_eq!(progress_fraction(101, Some(100), false), Some(1.0));
        assert_eq!(progress_fraction(0, None, true), Some(1.0));
        assert_eq!(progress_fraction(3, None, false), None);
        assert_eq!(progress_fraction(0, Some(0), false), None);
    }
    #[test]
    fn filters_do_not_treat_queued_or_failed_as_paused() {
        assert!(Filter::All.matches(Status::Error));
        assert!(!Filter::Paused.matches(Status::Error));
        assert!(!Filter::Paused.matches(Status::Queued));
        assert!(Filter::Paused.matches(Status::Stopped));
        assert!(Filter::Active.matches(Status::Downloading));
        assert!(Filter::Complete.matches(Status::Complete));
    }
}
