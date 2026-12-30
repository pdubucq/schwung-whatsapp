/*
 * Share with WhatsApp - Schwung tool UI
 *
 * Screens: service check, pair prompt, phone entry, pairing code, file
 * browser, send confirm, sending, result.
 *
 * The QuickJS UI cannot hold a WhatsApp connection: wa-service owns the
 * whatsmeow client. This script talks to it on 127.0.0.1:18472 through
 * host_http_request_background and polls state.json for send progress.
 *
 * Controls:
 *   Jog wheel   - scroll lists / change the digit being entered
 *   Jog click   - select, confirm, send / add the digit
 *   Back        - up one folder / cancel; at UserLibrary it exits the tool
 */

import * as os from 'os';
import * as std from 'std';

var MODULE_DIR = '/data/UserData/schwung/modules/tools/whatsapp';
var STATE_PATH = MODULE_DIR + '/state.json';
var CONFIG_PATH = MODULE_DIR + '/config.json';
var SERVICE_URL = 'http://127.0.0.1:18472';

var HTTP_RESP_PATH = MODULE_DIR + '/.ui-response.json';
var HTTP_STATUS_PATH = MODULE_DIR + '/.ui-status.json';
var HTTP_BODY_PATH = MODULE_DIR + '/.ui-request.json';

var BROWSER_ROOT = '/data/UserData/UserLibrary';

var SCREEN_W = 128;
var MAX_VISIBLE = 4;
var ROW_TOP = 15;
var ROW_H = 10;

var CC_MAIN_BUTTON = 3;
var CC_MAIN_KNOB = 14;
var CC_BACK = 51;
var MIDI_CC = 0xB0;

var DEFAULT_FONT = '/data/UserData/schwung/host/font.png';
var CODE_FONT = '/data/UserData/schwung/host/fonts/tamzen-20.png';

var VIEW_STARTING = 1;
var VIEW_SERVICE_OFF = 2;
var VIEW_PAIR_PROMPT = 3;
var VIEW_PHONE = 4;
var VIEW_PAIR_REQUEST = 5;
var VIEW_PAIR_CODE = 6;
var VIEW_LINKED = 7;
var VIEW_BROWSER = 8;
var VIEW_CONFIRM = 9;
var VIEW_SENDING = 10;
var VIEW_RESULT = 11;

var PICK_OPTIONS = ['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '<-', 'OK'];

var PAIR_CODE_TTL_MS = 60000;
var LINKED_HOLD_MS = 1200;
var STATUS_POLL_MS = 1500;
var SEND_POLL_MS = 300;
var SEND_LIVE_POLL_MS = 2500;

var view = VIEW_STARTING;

var httpPending = null;

var lastStatus = null;
var pairError = '';
var phoneInput = '+';
var phonePickIndex = 0;
var pairCode = '';
var pairPhone = '';
var pairExpiresAt = 0;
var linkedHoldUntil = 0;
var pollAt = 0;

var browser = { dir: BROWSER_ROOT, entries: [], sel: 0, top: 0, error: '' };
var confirmEntryPath = '';
var confirmEntryName = '';
var confirmRecipient = '';

var sendingPath = '';
var sendingName = '';
var sendingStartedAt = 0;
var sendAccepted = false;
var sendStateAt = 0;
var sendLiveAt = 0;

var resultOk = false;
var resultLines = [];

function nowMs() {
    return Date.now();
}

function setView(v) {
    view = v;
}

function announce(text) {
    if (typeof host_announce_screenreader === 'function') {
        try { host_announce_screenreader(String(text)); } catch (e) {}
    }
}

function readJsonFile(path) {
    var text = host_read_file(path);
    if (!text) return null;
    try { return JSON.parse(text); } catch (e) { return null; }
}

function readState() {
    return readJsonFile(STATE_PATH);
}

function configuredRecipient() {
    var cfg = readJsonFile(CONFIG_PATH);
    if (cfg && typeof cfg.recipient === 'string' && cfg.recipient.replace(/\s+/g, '') !== '') {
        return cfg.recipient.trim();
    }
    return '';
}

/* ============ HTTP bridge ============ */

function httpBusy() {
    return !!httpPending;
}

function startHttp(opts, cb) {
    if (httpPending) return false;
    try { std.remove(HTTP_STATUS_PATH); } catch (e) {}

    var req = {
        url: SERVICE_URL + opts.path,
        method: opts.method || 'GET',
        response_path: HTTP_RESP_PATH,
        status_path: HTTP_STATUS_PATH,
        timeout_seconds: opts.timeout || 10
    };
    if (opts.body !== undefined) {
        if (!host_write_file(HTTP_BODY_PATH, JSON.stringify(opts.body))) {
            cb({ ok: false, unreachable: false, httpStatus: 0, body: null, error: 'cannot write request' });
            return false;
        }
        req.body_path = HTTP_BODY_PATH;
        req.headers = ['Content-Type: application/json'];
    }

    var started = false;
    try { started = host_http_request_background(req); } catch (e) { started = false; }
    if (!started) {
        cb({ ok: false, unreachable: false, httpStatus: 0, body: null, error: 'cannot reach service' });
        return false;
    }

    httpPending = {
        cb: cb,
        startedAt: nowMs(),
        limitMs: ((opts.timeout || 10) + 5) * 1000
    };
    return true;
}

function pumpHttp() {
    if (!httpPending) return;

    var statusText = host_read_file(HTTP_STATUS_PATH);
    if (statusText) {
        var st = null;
        try { st = JSON.parse(statusText); } catch (e) {}
        if (st && typeof st === 'object') {
            var p = httpPending;
            httpPending = null;

            var curlExit = (typeof st.curl_exit === 'number') ? st.curl_exit : 0;
            var httpStatus = (typeof st.http_status === 'number') ? st.http_status : 0;
            var raw = host_read_file(HTTP_RESP_PATH) || '';
            var body = null;
            if (raw) { try { body = JSON.parse(raw); } catch (e) {} }
            var errMsg = '';
            if (body && typeof body === 'object' && body.error) errMsg = String(body.error);

            p.cb({
                ok: curlExit === 0 && httpStatus >= 200 && httpStatus < 300,
                unreachable: curlExit !== 0,
                httpStatus: httpStatus,
                curlExit: curlExit,
                body: body,
                error: errMsg
            });
            return;
        }
    }

    if (nowMs() - httpPending.startedAt > httpPending.limitMs) {
        var timedOut = httpPending.cb;
        httpPending = null;
        timedOut({
            ok: false,
            unreachable: true,
            httpStatus: 0,
            curlExit: -1,
            body: null,
            error: 'request timed out'
        });
    }
}

function requestStatus(cb) {
    return startHttp({ path: '/status', method: 'GET', timeout: 5 }, function (res) {
        if (cb) cb(res);
    });
}

function enterServiceOff() {
    setView(VIEW_SERVICE_OFF);
    announce('Service off. Enable it on the module page.');
}

function exitTool() {
    if (typeof host_exit_module === 'function') {
        host_exit_module();
    }
}

/* ============ Startup / pairing ============ */

function retryStartup() {
    setView(VIEW_STARTING);
    checkStatusForStartup();
}

function checkStatusForStartup() {
    requestStatus(function (res) {
        if (view !== VIEW_STARTING) return;
        if (res.unreachable) {
            enterServiceOff();
            return;
        }
        if (!res.ok) {
            pairError = res.error || 'Service error';
            setView(VIEW_PAIR_PROMPT);
            announce('Service error');
            return;
        }
        lastStatus = res.body || {};
        if (lastStatus.linked) {
            startBrowserAtRoot();
        } else {
            pairError = lastStatus.error || '';
            setView(VIEW_PAIR_PROMPT);
            announce('Not linked. Click to pair');
        }
    });
}

function goPhoneEntry() {
    phoneInput = (pairPhone && pairPhone.charAt(0) === '+') ? pairPhone : '+';
    phonePickIndex = 0;
    pairError = '';
    setView(VIEW_PHONE);
    announce('Enter phone number');
}

function phonePickText() {
    var opt = PICK_OPTIONS[phonePickIndex];
    if (opt === '<-') return 'DEL';
    return opt;
}

function isValidPhone(str) {
    if (str.length < 8 || str.length > 16) return false;      /* "+" + 7..15 digits */
    if (str.charAt(0) !== '+' || str.charAt(1) === '0') return false;
    for (var i = 1; i < str.length; i++) {
        var c = str.charAt(i);
        if (c < '0' || c > '9') return false;
    }
    return true;
}

function phoneClick() {
    var opt = PICK_OPTIONS[phonePickIndex];

    if (opt === '<-') {
        if (phoneInput.length > 1) {
            phoneInput = phoneInput.slice(0, -1);
            announce('Deleted');
        } else {
            announce('Number empty');
        }
        return;
    }

    if (opt === 'OK') {
        if (!isValidPhone(phoneInput)) {
            announce('Number incomplete');
            return;
        }
        pairPhone = phoneInput;
        submitPair();
        return;
    }

    if (phoneInput.length >= 16) {
        announce('Number too long');
        return;
    }
    phoneInput += opt;
    announce(opt);
}

function speakCode(code) {
    return String(code).replace('-', ' dash ').split('').join(' ');
}

function submitPair() {
    if (httpBusy()) return;

    pairError = '';
    setView(VIEW_PAIR_REQUEST);
    var started = startHttp({
        path: '/pair',
        method: 'POST',
        body: { phone: pairPhone },
        timeout: 35
    }, function (res) {
        if (view !== VIEW_PAIR_REQUEST) return;

        if (res.unreachable) {
            enterServiceOff();
            return;
        }
        if (!res.ok || !res.body || typeof res.body.code !== 'string') {
            pairError = res.error || 'Pairing failed';
            setView(VIEW_PAIR_PROMPT);
            announce('Pairing failed: ' + pairError);
            return;
        }

        pairCode = res.body.code;
        pairExpiresAt = nowMs() + PAIR_CODE_TTL_MS;
        var st = readState();
        if (st && st.pairing && typeof st.pairing.expires === 'string') {
            var parsed = Date.parse(st.pairing.expires);
            if (!isNaN(parsed) && parsed > nowMs()) pairExpiresAt = parsed;
        }
        pollAt = nowMs() + 1000;
        setView(VIEW_PAIR_CODE);
        announce('Code ' + speakCode(pairCode));
    });
    if (!started) {
        setView(VIEW_PHONE);
    }
}

function pollPairing() {
    pollAt = nowMs() + STATUS_POLL_MS;
    requestStatus(function (res) {
        if (view !== VIEW_PAIR_CODE) return;
        if (res.unreachable) {
            enterServiceOff();
            return;
        }
        if (!res.ok || !res.body) return;
        lastStatus = res.body;

        if (lastStatus.linked) {
            pairCode = '';
            linkedHoldUntil = nowMs() + LINKED_HOLD_MS;
            setView(VIEW_LINKED);
            announce('Linked');
            return;
        }
        if (lastStatus.state === 'idle' && lastStatus.error && lastStatus.error !== 'pairing code expired') {
            pairError = lastStatus.error;
            setView(VIEW_PAIR_PROMPT);
            announce('Pairing failed: ' + pairError);
        }
    });
}

/* ============ File browser ============ */

var CHUNK_RE = /(\d+)/;

/* Case-insensitive natural sort, same order the rest of the device uses. */
function compareNames(a, b) {
    var x = String(a == null ? '' : a);
    var y = String(b == null ? '' : b);
    var xs = x.toLowerCase().split(CHUNK_RE);
    var ys = y.toLowerCase().split(CHUNK_RE);
    var n = Math.min(xs.length, ys.length);
    for (var i = 0; i < n; i++) {
        var p = xs[i], q = ys[i];
        if (p === q) continue;
        if (i % 2 === 1) {
            var d = Number(p) - Number(q);
            if (d !== 0) return d < 0 ? -1 : 1;
            if (p.length !== q.length) return p.length < q.length ? -1 : 1;
            continue;
        }
        return p < q ? -1 : 1;
    }
    if (xs.length !== ys.length) return xs.length < ys.length ? -1 : 1;
    return x < y ? -1 : x > y ? 1 : 0;
}

function readdirNames(path) {
    try {
        var out = os.readdir(path);
        if (!out) return null;
        if (Array.isArray(out)) {
            if (out.length > 0 && Array.isArray(out[0])) return out[0];
            return out;
        }
        return null;
    } catch (e) {
        return null;
    }
}

function statObject(path) {
    try {
        var st = os.stat(path);
        if (!st) return null;
        if (Array.isArray(st)) return st[0] || null;
        return st;
    } catch (e) {
        return null;
    }
}

function isDirectory(path) {
    var st = statObject(path);
    if (!st || typeof st !== 'object') return false;
    if (typeof st.isDirectory === 'function') return !!st.isDirectory();
    if (typeof st.mode === 'number') return (st.mode & 0o170000) === 0o040000;
    if (st.type === 'directory' || st.type === 'dir') return true;
    return false;
}

function parentDir(path) {
    var idx = path.lastIndexOf('/');
    if (idx <= 0) return '/';
    return path.slice(0, idx);
}

function baseName(path) {
    var idx = path.lastIndexOf('/');
    return idx >= 0 ? path.slice(idx + 1) : path;
}

function loadDir(dir, selectPath) {
    browser.dir = dir;
    browser.error = '';
    browser.entries = [];

    var names = readdirNames(dir);
    if (names === null) {
        browser.error = 'Cannot read folder';
        browser.sel = 0;
        browser.top = 0;
        return;
    }

    var dirs = [];
    var files = [];
    for (var i = 0; i < names.length; i++) {
        var name = names[i];
        if (!name || name === '.' || name === '..') continue;
        var full = (dir === '/') ? ('/' + name) : (dir + '/' + name);
        if (isDirectory(full)) {
            dirs.push({ kind: 'dir', name: name, path: full });
        } else {
            files.push({ kind: 'file', name: name, path: full });
        }
    }
    dirs.sort(function (a, b) { return compareNames(a.name, b.name); });
    files.sort(function (a, b) { return compareNames(a.name, b.name); });

    browser.entries = dirs.concat(files);
    browser.sel = 0;
    if (selectPath) {
        for (var j = 0; j < browser.entries.length; j++) {
            if (browser.entries[j].path === selectPath) {
                browser.sel = j;
                break;
            }
        }
    }
    browser.top = 0;
    ensureSelectionVisible();
}

function ensureSelectionVisible() {
    if (browser.sel < browser.top) browser.top = browser.sel;
    if (browser.sel >= browser.top + MAX_VISIBLE) browser.top = browser.sel - MAX_VISIBLE + 1;
    var maxTop = Math.max(0, browser.entries.length - MAX_VISIBLE);
    if (browser.top > maxTop) browser.top = maxTop;
    if (browser.top < 0) browser.top = 0;
}

function startBrowserAtRoot() {
    loadDir(BROWSER_ROOT, '');
    setView(VIEW_BROWSER);
    announce(baseName(BROWSER_ROOT));
}

function openConfirm(entry) {
    confirmEntryPath = entry.path;
    confirmEntryName = entry.name;
    confirmRecipient = configuredRecipient();
    setView(VIEW_CONFIRM);
    announce('Send ' + entry.name + ' to ' + (confirmRecipient || 'yourself'));
}

/* ============ Sending ============ */

function showResult(ok, lines) {
    resultOk = ok;
    resultLines = lines || [];
    setView(VIEW_RESULT);
    announce(ok ? 'Sent' : ('Not sent. ' + resultLines.join(' ')));
}

function startSend() {
    if (httpBusy()) return;

    sendingPath = confirmEntryPath;
    sendingName = confirmEntryName;
    sendingStartedAt = nowMs();
    sendAccepted = false;
    sendStateAt = 0;
    sendLiveAt = 0;
    resultOk = false;
    resultLines = [];
    setView(VIEW_SENDING);
    announce('Sending ' + sendingName);

    var started = startHttp({
        path: '/send',
        method: 'POST',
        body: { path: sendingPath },
        timeout: 15
    }, function (res) {
        if (view !== VIEW_SENDING) return;

        if (res.unreachable) {
            showResult(false, ['Service off', 'Enable it on the', 'module page']);
            return;
        }
        if (!res.ok) {
            var msg = res.error || ('Send failed (' + res.httpStatus + ')');
            showResult(false, wrapLines(msg, 20, 3));
            return;
        }
        sendAccepted = true;
        sendStateAt = nowMs() + SEND_POLL_MS;
        sendLiveAt = nowMs() + SEND_LIVE_POLL_MS;
    });
    if (!started) {
        setView(VIEW_CONFIRM);
    }
}

function tickSending(now) {
    if (!sendAccepted) return;

    if (now >= sendStateAt) {
        sendStateAt = now + SEND_POLL_MS;
        var st = readState();
        if (st && st.send) {
            if (st.send.status === 'sent') {
                showResult(true, []);
                return;
            }
            if (st.send.status === 'error') {
                showResult(false, wrapLines(st.send.error || 'Send failed', 20, 3));
                return;
            }
        }
    }

    if (now >= sendLiveAt && !httpBusy()) {
        sendLiveAt = now + SEND_LIVE_POLL_MS;
        requestStatus(function (res) {
            if (view !== VIEW_SENDING) return;
            if (res.unreachable) {
                showResult(false, ['Service off', 'Enable it on the', 'module page']);
            } else if (res.ok && res.body && res.body.linked === false) {
                showResult(false, ['Not linked', 'Re-pair to send']);
            }
        });
    }
}

/* ============ Input ============ */

function decodeDelta(value) {
    if (value === 0) return 0;
    if (value >= 1 && value <= 63) return value;
    if (value >= 65 && value <= 127) return -(128 - value);
    return 0;
}

function handleJog(delta) {
    if (!delta) return;

    switch (view) {
        case VIEW_PHONE: {
            var n = PICK_OPTIONS.length;
            phonePickIndex = ((phonePickIndex + delta) % n + n) % n;
            announce(phonePickText() === 'DEL' ? 'delete' : phonePickText());
            break;
        }
        case VIEW_BROWSER: {
            if (browser.entries.length === 0) break;
            var next = browser.sel + delta;
            if (next < 0) next = 0;
            if (next >= browser.entries.length) next = browser.entries.length - 1;
            if (next !== browser.sel) {
                browser.sel = next;
                ensureSelectionVisible();
                announce(browser.entries[browser.sel].name);
            }
            break;
        }
    }
}

function handleClick() {
    switch (view) {
        case VIEW_STARTING:
        case VIEW_LINKED:
        case VIEW_PAIR_REQUEST:
            break;
        case VIEW_SERVICE_OFF:
            retryStartup();
            break;
        case VIEW_PAIR_PROMPT:
            goPhoneEntry();
            break;
        case VIEW_PHONE:
            phoneClick();
            break;
        case VIEW_PAIR_CODE:
            if (!httpBusy()) submitPair();
            break;
        case VIEW_BROWSER: {
            var entry = browser.entries[browser.sel];
            if (!entry) break;
            if (entry.kind === 'dir') {
                loadDir(entry.path, '');
                announce(baseName(entry.path));
            } else {
                openConfirm(entry);
            }
            break;
        }
        case VIEW_CONFIRM:
            startSend();
            break;
        case VIEW_RESULT:
            setView(VIEW_BROWSER);
            announce(baseName(browser.dir));
            break;
        case VIEW_SENDING:
            announce('Sending');
            break;
    }
}

function handleBack() {
    switch (view) {
        case VIEW_STARTING:
        case VIEW_SERVICE_OFF:
        case VIEW_PAIR_PROMPT:
            exitTool();
            break;
        case VIEW_PHONE:
            setView(VIEW_PAIR_PROMPT);
            announce('Back');
            break;
        case VIEW_PAIR_CODE:
            setView(VIEW_PHONE);
            announce('Phone number');
            break;
        case VIEW_PAIR_REQUEST:
            break;
        case VIEW_BROWSER:
            if (browser.dir === BROWSER_ROOT) {
                exitTool();
            } else {
                var leaving = browser.dir;
                loadDir(parentDir(browser.dir), leaving);
                announce(baseName(browser.dir));
            }
            break;
        case VIEW_CONFIRM:
            setView(VIEW_BROWSER);
            announce(confirmEntryName);
            break;
        case VIEW_RESULT:
            setView(VIEW_BROWSER);
            announce(baseName(browser.dir));
            break;
        case VIEW_SENDING:
            break;
        case VIEW_LINKED:
            break;
    }
}

globalThis.onMidiMessageInternal = function (data) {
    if (!data || data.length < 3) return;
    var status = data[0] & 0xF0;
    var cc = data[1];
    var val = data[2];
    if (status !== MIDI_CC) return;

    if (cc === CC_MAIN_KNOB && val > 0) {
        handleJog(decodeDelta(val));
        return;
    }
    if (cc === CC_MAIN_BUTTON && val > 0) {
        handleClick();
        return;
    }
    if (cc === CC_BACK && val > 0) {
        handleBack();
    }
};

/* ============ Drawing ============ */

function setFontMaybe(path) {
    if (typeof set_font !== 'function') return false;
    try { return !!set_font(path); } catch (e) { return false; }
}

function useDefaultFont() {
    setFontMaybe(DEFAULT_FONT);
}

function fitText(str, maxWidth) {
    if (!str) return '';
    if (maxWidth <= 0) return '';
    if (text_width(str) <= maxWidth) return str;
    var out = str;
    while (out.length > 0 && text_width(out + '..') > maxWidth) {
        out = out.slice(0, -1);
    }
    return out.length > 0 ? out + '..' : '';
}

function wrapLines(text, maxChars, maxLines) {
    var words = String(text).split(/\s+/);
    var lines = [];
    var cur = '';
    for (var i = 0; i < words.length; i++) {
        var w = words[i];
        if (!w) continue;
        while (w.length > maxChars) {
            if (cur) { lines.push(cur); cur = ''; }
            lines.push(w.slice(0, maxChars));
            w = w.slice(maxChars);
        }
        if (!cur) cur = w;
        else if (cur.length + 1 + w.length <= maxChars) cur += ' ' + w;
        else { lines.push(cur); cur = w; }
    }
    if (cur) lines.push(cur);

    var overflow = lines.length > maxLines;
    if (overflow) lines = lines.slice(0, maxLines);
    if (overflow) {
        var last = lines[maxLines - 1];
        if (last.length > maxChars - 2) last = last.slice(0, maxChars - 2);
        lines[maxLines - 1] = last + '..';
    }
    return lines;
}

function drawHeader(title, right) {
    useDefaultFont();
    print(2, 2, fitText(title, right ? 80 : 124), 1);
    if (right) {
        var rw = text_width(right);
        print(SCREEN_W - rw - 2, 2, right, 1);
    }
    fill_rect(0, 12, SCREEN_W, 1, 1);
}

function drawFooter(leftHint, rightHint) {
    useDefaultFont();
    fill_rect(0, 55, SCREEN_W, 1, 1);
    if (leftHint) print(2, 57, leftHint, 1);
    if (rightHint) {
        var rw = text_width(rightHint);
        print(SCREEN_W - rw - 2, 57, rightHint, 1);
    }
}

function drawTick(x, y, color) {
    fill_rect(x, y + 2, 2, 2, color);
    fill_rect(x + 2, y + 4, 2, 2, color);
    fill_rect(x + 4, y + 6, 2, 2, color);
    fill_rect(x + 6, y + 4, 2, 2, color);
    fill_rect(x + 8, y + 2, 2, 2, color);
    fill_rect(x + 10, y, 2, 2, color);
}

function drawList(entries, sel, top) {
    for (var row = 0; row < MAX_VISIBLE; row++) {
        var idx = top + row;
        if (idx >= entries.length) break;
        var entry = entries[idx];
        var y = ROW_TOP + row * ROW_H;
        var label = entry.kind === 'dir' ? ('[' + entry.name + ']') : entry.name;
        var selected = idx === sel;
        if (selected) fill_rect(0, y - 1, SCREEN_W, ROW_H - 1, 1);
        print(2, y, fitText(label, SCREEN_W - 4), selected ? 0 : 1);
    }
}

function drawStarting() {
    clear_screen();
    drawHeader('WhatsApp');
    print(4, 26, 'Checking...', 1);
}

function drawServiceOff() {
    clear_screen();
    drawHeader('WhatsApp');
    print(4, 17, 'Service off', 1);
    print(4, 29, 'Enable it on the', 1);
    print(4, 38, 'module page in', 1);
    print(4, 47, 'Schwung Manager', 1);
    drawFooter('Click: retry', 'Back');
}

function drawPairPrompt() {
    clear_screen();
    drawHeader('WhatsApp');
    if (pairError) {
        var lines = wrapLines(pairError, 20, 3);
        for (var i = 0; i < lines.length; i++) {
            print(4, 18 + i * 11, fitText(lines[i], 120), 1);
        }
    } else {
        print(4, 22, 'Not linked', 1);
        print(4, 34, 'Click to pair', 1);
    }
    drawFooter('Click: pair', 'Back');
}

function drawPhone() {
    clear_screen();
    drawHeader('Phone number');

    useDefaultFont();
    print(2, 17, phoneInput, 1);
    fill_rect(2 + text_width(phoneInput) + 1, 17, 5, 7, 1);

    var boxW = 46;
    var boxH = 15;
    var boxX = Math.floor((SCREEN_W - boxW) / 2);
    var boxY = 29;
    fill_rect(boxX, boxY, boxW, boxH, 1);
    fill_rect(boxX + 1, boxY + 1, boxW - 2, boxH - 2, 0);
    var pick = phonePickText();
    var pw = text_width(pick);
    print(Math.floor((SCREEN_W - pw) / 2), boxY + 4, pick, 1);

    drawFooter('Click: add', 'Back: cancel');
}

function drawPairRequest() {
    clear_screen();
    drawHeader('Pair');
    print(4, 27, 'Requesting code...', 1);
    drawFooter('', '');
}

function drawPairCode() {
    clear_screen();

    var remaining = Math.ceil((pairExpiresAt - nowMs()) / 1000);
    if (remaining < 0) remaining = 0;
    var right = remaining > 0 ? (remaining + 's') : 'Expired';
    drawHeader('Link code', right);

    if (setFontMaybe(CODE_FONT)) {
        var cw = text_width(pairCode);
        var cx = Math.floor((SCREEN_W - cw) / 2);
        if (cx < 0) cx = 0;
        print(cx, 13, pairCode, 1);
    } else {
        useDefaultFont();
        var cw2 = text_width(pairCode);
        print(Math.floor((SCREEN_W - cw2) / 2), 22, pairCode, 1);
    }
    useDefaultFont();

    print(2, 34, 'WhatsApp > Linked', 1);
    print(2, 41, 'devices > Link with', 1);
    print(2, 48, 'phone number', 1);

    drawFooter(remaining > 0 ? 'Click: refresh' : 'Click: new code', 'Back');
}

function drawLinked() {
    clear_screen();
    drawHeader('WhatsApp');
    useDefaultFont();
    var label = 'Linked';
    var lw = text_width(label);
    var total = lw + 4 + 12;
    var x = Math.floor((SCREEN_W - total) / 2);
    print(x, 27, label, 1);
    drawTick(x + lw + 4, 26, 1);
    drawFooter('', '');
}

function drawBrowser() {
    clear_screen();

    var title = baseName(browser.dir) || browser.dir;
    drawHeader(title);

    if (browser.error) {
        print(4, 26, fitText(browser.error, 120), 1);
        drawFooter('', 'Back');
        return;
    }

    if (browser.entries.length === 0) {
        print(4, 26, '(empty)', 1);
        drawFooter('', 'Back');
        return;
    }

    drawList(browser.entries, browser.sel, browser.top);

    var selected = browser.entries[browser.sel];
    var hint = '';
    if (selected) hint = selected.kind === 'dir' ? 'Click: open' : 'Click: send';
    drawFooter(hint, 'Back');
}

function drawConfirm() {
    clear_screen();
    drawHeader('Send file');
    print(2, 16, fitText('"' + confirmEntryName + '"', 124), 1);
    var target = confirmRecipient ? ('To ' + confirmRecipient) : 'To yourself';
    print(2, 29, fitText(target, 124), 1);
    drawFooter('Click: send', 'Back');
}

function drawSending() {
    clear_screen();
    drawHeader('Sending');
    print(2, 16, fitText(sendingName, 124), 1);

    var dots = 1 + (Math.floor((nowMs() - sendingStartedAt) / 400) % 3);
    print(2, 29, 'Sending' + '...'.slice(0, dots), 1);

    /* Indeterminate progress bar. */
    var barX = 12, barY = 42, barW = 104, barH = 7;
    fill_rect(barX, barY, barW, barH, 1);
    fill_rect(barX + 1, barY + 1, barW - 2, barH - 2, 0);
    var blockW = 18;
    var span = barW - 4 - blockW;
    var phase = Math.floor((nowMs() - sendingStartedAt) / 35) % (span * 2);
    var offset = phase <= span ? phase : (span * 2 - phase);
    fill_rect(barX + 2 + offset, barY + 1, blockW, barH - 2, 1);

    drawFooter('', '');
}

function drawResult() {
    clear_screen();
    if (resultOk) {
        drawHeader('Sent');
        useDefaultFont();
        var label = 'Sent';
        var lw = text_width(label);
        var total = lw + 4 + 12;
        var x = Math.floor((SCREEN_W - total) / 2);
        print(x, 24, label, 1);
        drawTick(x + lw + 4, 23, 1);
        print(2, 42, fitText(sendingName, 124), 1);
    } else {
        drawHeader('Not sent');
        for (var i = 0; i < resultLines.length && i < 3; i++) {
            print(2, 16 + i * 11, fitText(resultLines[i], 124), 1);
        }
    }
    drawFooter('Click: back', '');
}

function draw() {
    switch (view) {
        case VIEW_STARTING: drawStarting(); break;
        case VIEW_SERVICE_OFF: drawServiceOff(); break;
        case VIEW_PAIR_PROMPT: drawPairPrompt(); break;
        case VIEW_PHONE: drawPhone(); break;
        case VIEW_PAIR_REQUEST: drawPairRequest(); break;
        case VIEW_PAIR_CODE: drawPairCode(); break;
        case VIEW_LINKED: drawLinked(); break;
        case VIEW_BROWSER: drawBrowser(); break;
        case VIEW_CONFIRM: drawConfirm(); break;
        case VIEW_SENDING: drawSending(); break;
        case VIEW_RESULT: drawResult(); break;
    }
}

function handleTimedTransitions() {
    var now = nowMs();
    if (view === VIEW_LINKED) {
        if (now >= linkedHoldUntil) startBrowserAtRoot();
    } else if (view === VIEW_PAIR_CODE) {
        if (now >= pollAt && !httpBusy()) pollPairing();
    } else if (view === VIEW_SENDING) {
        tickSending(now);
    }
}

globalThis.init = function () {
    view = VIEW_STARTING;
    httpPending = null;
    lastStatus = null;
    pairError = '';
    phoneInput = '+';
    phonePickIndex = 0;
    pairCode = '';
    pairPhone = '';
    pairExpiresAt = 0;
    linkedHoldUntil = 0;
    pollAt = 0;
    browser = { dir: BROWSER_ROOT, entries: [], sel: 0, top: 0, error: '' };
    confirmEntryPath = '';
    confirmEntryName = '';
    confirmRecipient = '';
    sendingPath = '';
    sendingName = '';
    sendingStartedAt = 0;
    sendAccepted = false;
    sendStateAt = 0;
    sendLiveAt = 0;
    resultOk = false;
    resultLines = [];

    checkStatusForStartup();
};

globalThis.tick = function () {
    pumpHttp();
    handleTimedTransitions();
    draw();
};
