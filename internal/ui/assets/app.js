const standardMethods = ['GET', 'POST', 'PUT', 'PATCH', 'DELETE', 'HEAD', 'OPTIONS'];

const messages = {
  en: {
    appTitle: 'Console',
    streamConnecting: 'Live stream connecting...',
    streamConnected: 'Live stream connected',
    streamDisconnected: 'Live stream disconnected. Reconnecting...',
    language: 'Language',
    logout: 'Logout',
    activeRoutes: 'Active routes',
    sendTestRequest: 'Send test request',
    route: 'Route',
    method: 'Method',
    pathArgs: 'Path args',
    finalUrl: 'Final URL',
    queryParams: 'Query params',
    headers: 'Headers',
    body: 'Body',
    add: 'Add',
    remove: 'Remove',
    key: 'Key',
    value: 'Value',
    send: 'Send',
    jsonExample: 'JSON example',
    clearBody: 'Clear body',
    noTestResult: 'No test response yet.',
    requestHistory: 'Request history',
    pauseLive: 'Pause live',
    resumeLive: 'Resume live',
    clear: 'Clear',
    autoRefresh: 'Auto refresh',
    filterPlaceholder: 'Filter by route, path, request id',
    waitingRequests: 'Waiting for requests...',
    noFilterEvents: 'No events match the filter.',
    noPathArgs: 'This route has no path args.',
    required: 'required',
    optional: 'optional',
    default: 'default',
    known: 'known',
    response: 'Response',
    targets: 'Цели',
    validations: 'Validations',
    modifications: 'Modifications',
    status: 'Status',
    duration: 'Duration',
    source: 'Source',
    requestId: 'Request ID',
    routeName: 'Route',
    clientIp: 'Client IP',
    targetResults: 'Target results',
    bodyPreview: 'Body preview',
    rawDetails: 'Raw details',
    testResponse: 'Test response',
    responseHeaders: 'Response headers',
    responseBody: 'Response body',
    timeout: 'Timeout',
    successLog: 'Success log',
    failLog: 'Fail log',
    args: 'Args',
    query: 'Query',
    ip: 'IP',
    successLabel: 'Success',
    errorLabel: 'Error',
    truncated: 'Truncated',
    showRoutes: 'Routes',
    showTest: 'Test request',
    testMode: 'Mode',
    modeDryRun: 'Dry run',
    modeSend: 'Send',
    generateCurl: 'Generate curl',
    curlCommand: 'curl command',
    copy: 'Copy',
    copied: 'Copied',
    copyFailed: 'Copy failed',
    preview: 'Preview',
    previewTargets: 'Preview targets',
    dryRunOk: 'Dry run passed',
    validationError: 'Validation error',
    empty: 'empty',
    helpRoute: 'Route configuration used to build this test request.',
    helpMethod: 'Allowed HTTP method for the selected route.',
    helpPathArgs: 'Values inserted into the selected route path pattern.',
    helpFinalUrl: 'Preview of the path and query that will be sent to the relay.',
    helpBody: 'Raw request body. Leave empty for methods that normally do not send a body.',
    helpTestMode: 'Dry run validates and previews without sending to target. Send performs the real request.',
  },
  ru: {
    appTitle: 'Консоль',
    streamConnecting: 'Live stream подключается...',
    streamConnected: 'Live stream подключен',
    streamDisconnected: 'Live stream отключен. Переподключение...',
    language: 'Язык',
    logout: 'Выйти',
    activeRoutes: 'Активные роуты',
    sendTestRequest: 'Отправить тестовый запрос',
    route: 'Роут',
    method: 'Метод',
    pathArgs: 'Аргументы пути',
    finalUrl: 'Итоговый URL',
    queryParams: 'Query параметры',
    headers: 'Заголовки',
    body: 'Body',
    add: 'Добавить',
    remove: 'Удалить',
    key: 'Ключ',
    value: 'Значение',
    send: 'Отправить',
    jsonExample: 'JSON пример',
    clearBody: 'Очистить body',
    noTestResult: 'Ответа тестового запроса пока нет.',
    requestHistory: 'История запросов',
    pauseLive: 'Пауза live',
    resumeLive: 'Возобновить live',
    clear: 'Очистить',
    autoRefresh: 'Автообновление',
    filterPlaceholder: 'Фильтр по роуту, path, request id',
    waitingRequests: 'Ожидание запросов...',
    noFilterEvents: 'Нет событий под фильтр.',
    noPathArgs: 'У этого роута нет аргументов пути.',
    required: 'обязательный',
    optional: 'опциональный',
    default: 'по умолчанию',
    known: 'из config',
    response: 'Ответ',
    targets: 'Targets',
    validations: 'Валидации',
    modifications: 'Модификации',
    status: 'Статус',
    duration: 'Длительность',
    source: 'Источник',
    requestId: 'Request ID',
    routeName: 'Роут',
    clientIp: 'IP клиента',
    targetResults: 'Результаты target',
    bodyPreview: 'Preview body',
    rawDetails: 'Исходные детали',
    testResponse: 'Ответ теста',
    responseHeaders: 'Заголовки ответа',
    responseBody: 'Body ответа',
    timeout: 'Timeout',
    successLog: 'Лог успеха',
    failLog: 'Лог ошибки',
    args: 'Аргументы',
    query: 'Query',
    ip: 'IP',
    successLabel: 'Успех',
    errorLabel: 'Ошибка',
    truncated: 'Усечено',
    showRoutes: 'Роуты',
    showTest: 'Тестовый запрос',
    testMode: 'Режим',
    modeDryRun: 'Проверка',
    modeSend: 'Отправить',
    generateCurl: 'Сгенерировать curl',
    curlCommand: 'curl команда',
    copy: 'Копировать',
    copied: 'Скопировано',
    copyFailed: 'Не удалось скопировать',
    preview: 'Предпросмотр',
    previewTargets: 'Цели предпросмотра',
    dryRunOk: 'Проверка успешна',
    validationError: 'Ошибка валидации',
    empty: 'пусто',
    helpRoute: 'Конфигурация роута, по которой собирается тестовый запрос.',
    helpMethod: 'HTTP метод, разрешенный выбранным роутом.',
    helpPathArgs: 'Значения, которые будут вставлены в path pattern выбранного роута.',
    helpFinalUrl: 'Preview path и query, которые будут отправлены в relay.',
    helpBody: 'Raw body запроса. Оставьте пустым для методов, которые обычно не отправляют body.',
    helpTestMode: 'Проверка валидирует и строит preview без отправки на target. Отправить выполняет реальный запрос.',
  },
};

const valueLabels = {
  en: {
    first_success: 'First success',
    all_success: 'All success',
    always_200: 'Always 200',
    aggregate: 'Aggregate',
    off: 'Off',
    message: 'Message',
    message_url: 'Message + URL',
    full: 'Full',
    string: 'String',
    int: 'Integer',
    float: 'Float',
    bool: 'Boolean',
    uuid: 'UUID',
    email: 'Email',
    allow: 'Allow',
    deny: 'Deny',
    set: 'Set',
    add: 'Add',
    append: 'Append',
    remove: 'Remove',
    replace: 'Replace',
    lowercase: 'Lowercase',
    uppercase: 'Uppercase',
    trim: 'Trim',
    success: 'Success',
    validation_failed: 'Validation failed',
    forward_failed: 'Forward failed',
    route_not_found: 'Route not found',
    body_too_large: 'Body too large',
    dry_run_ok: 'Dry run OK',
    dry_run_failed: 'Dry run failed',
    external: 'External',
    ui_test: 'UI test',
    ui_dry_run: 'UI dry run',
    true: 'Yes',
    false: 'No',
    GET: 'GET',
    POST: 'POST',
    PUT: 'PUT',
    PATCH: 'PATCH',
    DELETE: 'DELETE',
    HEAD: 'HEAD',
    OPTIONS: 'OPTIONS',
  },
  ru: {
    first_success: 'Первый успех',
    all_success: 'Все успешны',
    always_200: 'Всегда 200',
    aggregate: 'Агрегация',
    off: 'Выключено',
    message: 'Сообщение',
    message_url: 'Сообщение + URL',
    full: 'Полный',
    string: 'Строка',
    int: 'Целое',
    float: 'Дробное',
    bool: 'Boolean',
    uuid: 'UUID',
    email: 'Email',
    allow: 'Разрешить',
    deny: 'Запретить',
    set: 'Установить',
    add: 'Добавить',
    append: 'Дополнить',
    remove: 'Удалить',
    replace: 'Заменить',
    lowercase: 'Нижний регистр',
    uppercase: 'Верхний регистр',
    trim: 'Обрезать',
    success: 'Успех',
    validation_failed: 'Ошибка валидации',
    forward_failed: 'Ошибка пересылки',
    route_not_found: 'Роут не найден',
    body_too_large: 'Body слишком большой',
    dry_run_ok: 'Проверка успешна',
    dry_run_failed: 'Ошибка проверки',
    external: 'Внешний запрос',
    ui_test: 'Тест из UI',
    ui_dry_run: 'Проверка из UI',
    true: 'Да',
    false: 'Нет',
    GET: 'GET',
    POST: 'POST',
    PUT: 'PUT',
    PATCH: 'PATCH',
    DELETE: 'DELETE',
    HEAD: 'HEAD',
    OPTIONS: 'OPTIONS',
  },
};

const enumDescriptions = {
  en: {
    first_success: 'Return the first successful target response.',
    all_success: 'Success only when all targets succeed.',
    always_200: 'Always return the configured success status.',
    aggregate: 'Return aggregate JSON with all target results.',
    off: 'Disabled.',
    message: 'Send compact status message.',
    message_url: 'Send compact message with target URL.',
    full: 'Send full request details with a truncated body.',
    string: 'Text value.',
    int: 'Integer number.',
    float: 'Floating point number.',
    bool: 'Boolean value.',
    uuid: 'UUID value.',
    email: 'Email address.',
    allow: 'Allow only listed IP ranges.',
    deny: 'Deny listed IP ranges.',
    set: 'Set value.',
    add: 'Add another value.',
    append: 'Append to existing value.',
    remove: 'Remove value.',
    replace: 'Replace substring.',
    lowercase: 'Convert to lowercase.',
    uppercase: 'Convert to uppercase.',
    trim: 'Trim spaces.',
    success: 'The relay returned a successful result.',
    validation_failed: 'The request failed route validation and was not forwarded.',
    forward_failed: 'The request was forwarded, but no successful target result was returned.',
    route_not_found: 'No enabled route matched the request path.',
    body_too_large: 'Request body exceeded the configured size limit.',
    dry_run_ok: 'Dry run completed without forwarding to targets.',
    dry_run_failed: 'Dry run could not build a valid preview.',
    external: 'A request that came directly to the relay endpoint.',
    ui_test: 'A real request sent from the UI test form to target endpoints.',
    ui_dry_run: 'A preview request from the UI that does not contact targets.',
    true: 'Enabled or successful.',
    false: 'Disabled or unsuccessful.',
    GET: 'Read a resource without a request body.',
    POST: 'Submit data to a route or backend.',
    PUT: 'Replace or upsert a resource.',
    PATCH: 'Partially update a resource.',
    DELETE: 'Delete a resource.',
    HEAD: 'Read headers without a response body.',
    OPTIONS: 'Ask the server which options are supported.',
  },
  ru: {
    first_success: 'Вернуть первый успешный ответ target.',
    all_success: 'Успех только если все targets успешны.',
    always_200: 'Всегда вернуть настроенный success status.',
    aggregate: 'Вернуть aggregate JSON со всеми target results.',
    off: 'Выключено.',
    message: 'Отправить компактное сообщение статуса.',
    message_url: 'Отправить компактное сообщение с target URL.',
    full: 'Отправить полные детали запроса с усеченным body.',
    string: 'Текстовое значение.',
    int: 'Целое число.',
    float: 'Число с плавающей точкой.',
    bool: 'Boolean значение.',
    uuid: 'UUID значение.',
    email: 'Email адрес.',
    allow: 'Разрешить только перечисленные IP ranges.',
    deny: 'Запретить перечисленные IP ranges.',
    set: 'Установить значение.',
    add: 'Добавить еще одно значение.',
    append: 'Добавить к текущему значению.',
    remove: 'Удалить значение.',
    replace: 'Заменить подстроку.',
    lowercase: 'Привести к нижнему регистру.',
    uppercase: 'Привести к верхнему регистру.',
    trim: 'Обрезать пробелы.',
    success: 'Relay вернул успешный результат.',
    validation_failed: 'Запрос не прошел валидацию route и не был переслан.',
    forward_failed: 'Запрос был переслан, но успешного target result не получено.',
    route_not_found: 'Ни один включенный route не совпал с path запроса.',
    body_too_large: 'Body запроса превысил настроенный лимит.',
    dry_run_ok: 'Проверка завершилась без отправки на targets.',
    dry_run_failed: 'Проверка не смогла построить корректный preview.',
    external: 'Запрос пришел напрямую на relay endpoint.',
    ui_test: 'Реальный запрос из UI test form, отправленный на target endpoints.',
    ui_dry_run: 'Preview-запрос из UI без обращения к targets.',
    true: 'Включено или успешно.',
    false: 'Выключено или неуспешно.',
    GET: 'Получить ресурс без request body.',
    POST: 'Отправить данные в route или backend.',
    PUT: 'Заменить или создать ресурс.',
    PATCH: 'Частично обновить ресурс.',
    DELETE: 'Удалить ресурс.',
    HEAD: 'Получить headers без response body.',
    OPTIONS: 'Запросить поддерживаемые сервером возможности.',
  },
};

const state = {
  routes: [],
  events: [],
  paused: false,
  maxEvents: 200,
  language: localStorage.getItem('fanout-ui-language') || 'en',
  selectedRouteIndex: 0,
  showRoutes: localStorage.getItem('fanout-ui-show-routes') !== 'false',
  showTest: localStorage.getItem('fanout-ui-show-test') !== 'false',
};

const $ = (id) => document.getElementById(id);

function t(key) {
  return messages[state.language][key] || messages.en[key] || key;
}

function describe(value) {
  return enumDescriptions[state.language][value] || enumDescriptions.en[value] || value;
}

function labelValue(value) {
  return valueLabels[state.language][String(value)] || valueLabels.en[String(value)] || String(value);
}

function renderValue(value, kind = '') {
  const raw = String(value ?? '');
  return `<span class="value-badge value-${escapeAttr(kind)}" title="${escapeAttr(describe(raw))}" aria-label="${escapeAttr(describe(raw))}">${escapeHTML(labelValue(raw))}</span>`;
}

async function loadRoutes() {
  const response = await fetch('api/routes');
  if (!response.ok) throw new Error(`routes api failed: ${response.status}`);
  const data = await response.json();
  state.routes = data.routes || [];
  renderRoutes();
  fillTestRoutes();
}

function applyI18n() {
  document.documentElement.lang = state.language;
  document.querySelectorAll('[data-i18n]').forEach((node) => {
    node.textContent = t(node.dataset.i18n);
  });
  document.querySelectorAll('[data-i18n-placeholder]').forEach((node) => {
    node.placeholder = t(node.dataset.i18nPlaceholder);
  });
  document.querySelectorAll('[data-help]').forEach((node) => {
    node.title = t(node.dataset.help);
  });
  document.querySelectorAll('[data-value-kind][data-value]').forEach((node) => {
    node.textContent = labelValue(node.dataset.value);
    node.title = describe(node.dataset.value);
    node.setAttribute('aria-label', describe(node.dataset.value));
  });
  $('language').value = state.language;
  $('toggle-routes').checked = state.showRoutes;
  $('toggle-test').checked = state.showTest;
  $('pause-live').textContent = state.paused ? t('resumeLive') : t('pauseLive');
  applySectionVisibility();
}

function applySectionVisibility() {
  $('routes-card').classList.toggle('hidden', !state.showRoutes);
  $('test-card').classList.toggle('hidden', !state.showTest);
  document.querySelector('.layout').classList.toggle('routes-hidden', !state.showRoutes);
  document.querySelector('.layout').classList.toggle('test-hidden', !state.showTest);
}

function renderRoutes() {
  $('route-count').textContent = state.routes.length;
  $('routes').innerHTML = state.routes.map((route, index) => `
    <article class="route ${index === state.selectedRouteIndex ? 'selected' : ''}">
      <button class="route-select" type="button" data-route-index="${index}">
        <strong>${escapeHTML(route.name)}</strong>
        <span class="muted">${escapeHTML(displayMethods(route).join(', '))} ${escapeHTML(route.path)}</span>
      </button>
      <dl class="mini-grid">
        <div><dt>${t('response')}</dt><dd>${renderValue(route.response.mode, 'response')}</dd></div>
        <div><dt>${t('targets')}</dt><dd>${route.targets.length}</dd></div>
      </dl>
      <details>
        <summary>${t('targets')}</summary>
        <div class="stack">${route.targets.map(renderTarget).join('')}</div>
      </details>
      <details>
        <summary>${t('validations')}</summary>
        ${renderValidations(route)}
      </details>
      <details>
        <summary>${t('modifications')}</summary>
        ${renderModify(route.modify)}
      </details>
    </article>
  `).join('');
  document.querySelectorAll('[data-route-index]').forEach((button) => {
    button.addEventListener('click', () => {
      selectTestRoute(Number(button.dataset.routeIndex));
    });
  });
}

function renderTarget(target) {
  return `
    <div class="info-card">
      <strong>${escapeHTML(target.name)}</strong>
      <div class="muted mono">${escapeHTML(target.url)}</div>
      <dl class="mini-grid">
        <div><dt>${t('timeout')}</dt><dd>${target.timeout_seconds}s</dd></div>
        <div><dt>${t('successLog')}</dt><dd>${renderValue(target.logs.success.mode, 'log')}</dd></div>
        <div><dt>${t('failLog')}</dt><dd>${renderValue(target.logs.fail.mode, 'log')}</dd></div>
      </dl>
    </div>
  `;
}

function renderValidations(route) {
  const args = Object.entries(route.validations.args || {});
  return `
    ${renderRuleGroup(t('args'), args.map(([name, rule]) => ({ name, ...rule })))}
    ${renderRuleGroup(t('headers'), route.validations.headers || [])}
    ${renderRuleGroup(t('query'), route.validations.queries || [])}
    <div class="info-card">
      <strong>${t('ip')}</strong>
      ${renderValue(route.validations.ips.mode, 'ip')}
      <div class="muted">${escapeHTML((route.validations.ips.values || []).join(', ') || t('empty'))}</div>
    </div>
  `;
}

function renderRuleGroup(title, rules) {
  if (!rules.length) return `<div class="muted">${escapeHTML(title)}: ${t('empty')}</div>`;
  return `
    <div class="stack">
      <strong>${escapeHTML(title)}</strong>
      ${rules.map((rule) => `
        <div class="info-card">
          <span>${escapeHTML(rule.name)}</span>
          ${renderRuleBadges(rule)}
          <div class="muted">${escapeHTML(ruleHelp(rule))}</div>
        </div>
      `).join('')}
    </div>
  `;
}

function renderRuleBadges(rule) {
  const badges = [];
  if (rule.required) badges.push(t('required'));
  if (rule.type) badges.push(`${labelValue(rule.type)}: ${describe(rule.type)}`);
  if (rule.default) badges.push(`${t('default')}: ${rule.default}`);
  if (rule.regex) badges.push(`regex: ${rule.regex}`);
  return badges.map((badge) => `<span class="badge" title="${escapeHTML(badge)}">${escapeHTML(badge)}</span>`).join(' ');
}

function renderModify(modify) {
  const groups = [
    [t('args'), modify.args || []],
    [t('headers'), modify.headers || []],
    [t('query'), modify.queries || []],
  ];
  return groups.map(([title, rules]) => `
    <div class="stack">
      <strong>${escapeHTML(title)}</strong>
      ${rules.length ? rules.map((rule) => `
        <div class="info-card">
          <span>${escapeHTML(rule.name || '*')}</span>
          ${renderValue(rule.action, 'modify')}
          <div class="muted">${escapeHTML(rule.value || rule.old || t('empty'))}</div>
        </div>
      `).join('') : `<div class="muted">${t('empty')}</div>`}
    </div>
  `).join('');
}

function fillTestRoutes() {
  $('test-route').innerHTML = state.routes.map((route, index) => (
    `<option value="${index}">${escapeHTML(route.name)}</option>`
  )).join('');
  if (state.routes[0]) selectTestRoute(state.selectedRouteIndex);
}

function selectTestRoute(index) {
  const route = state.routes[index] || state.routes[0];
  if (!route) return;
  state.selectedRouteIndex = index;
  $('test-route').value = String(index);
  $('test-method').innerHTML = displayMethods(route).map((method) => `<option title="${escapeAttr(describe(method))}">${escapeHTML(method)}</option>`).join('');
  renderPathArgs(route);
  renderKnownRows('query-rows', route.validations.queries || []);
  renderKnownRows('header-rows', route.validations.headers || []);
  updateURLPreview();
  renderRoutes();
}

function displayMethods(route) {
  return route.methods && route.methods.length ? route.methods : standardMethods;
}

function renderPathArgs(route) {
  const args = parsePathArgs(route.path);
  if (!args.length) {
    $('path-args').innerHTML = `<div class="muted">${t('noPathArgs')}</div>`;
    return;
  }
  $('path-args').innerHTML = args.map((arg) => {
    const rule = (route.validations.args || {})[arg.name] || {};
    const value = route.defaults.args?.[arg.name] || rule.default || `test-${arg.name}`;
    const help = ruleHelp(rule);
    return `
      <label class="field path-arg" data-arg-name="${escapeHTML(arg.name)}">
        <span class="label-row">
          <span>${escapeHTML(arg.name)}</span>
          <span class="badge">${arg.optional ? t('optional') : t('required')}</span>
          <span class="help" title="${escapeHTML(help)}">?</span>
        </span>
        <input value="${escapeHTML(value)}">
      </label>
    `;
  }).join('');
  document.querySelectorAll('#path-args input').forEach((input) => {
    input.addEventListener('input', updateURLPreview);
  });
}

function renderKnownRows(containerId, rules) {
  const container = $(containerId);
  container.innerHTML = '';
  rules.forEach((rule) => addKVRow(containerId, rule.name, rule.default || '', ruleHelp(rule), true));
}

function addKVRow(containerId, key = '', value = '', help = '', known = false) {
  const row = document.createElement('div');
  row.className = 'kv-row';
  row.innerHTML = `
    <input class="kv-key" placeholder="${t('key')}" value="${escapeAttr(key)}">
    <input class="kv-value" placeholder="${t('value')}" value="${escapeAttr(value)}">
    ${known ? `<span class="badge" title="${escapeAttr(help)}">${t('known')}</span>` : '<span></span>'}
    <button class="secondary small kv-remove" type="button">${t('remove')}</button>
  `;
  row.querySelector('.kv-remove').addEventListener('click', () => {
    row.remove();
    updateURLPreview();
  });
  row.querySelectorAll('input').forEach((input) => {
    input.addEventListener('input', updateURLPreview);
  });
  $(containerId).appendChild(row);
  updateURLPreview();
}

function updateURLPreview() {
  const route = state.routes[state.selectedRouteIndex];
  if (!route) return;
  const values = {};
  document.querySelectorAll('.path-arg').forEach((label) => {
    values[label.dataset.argName] = label.querySelector('input').value;
  });
  let path = route.path.replace(/\{([^}?]+)\??\}/g, (_, name) => encodeURIComponent(values[name] || ''));
  const query = collectKV('query-rows');
  const params = new URLSearchParams(query);
  $('url-preview').value = params.toString() ? `${path}?${params.toString()}` : path;
}

function collectKV(containerId) {
  const values = [];
  document.querySelectorAll(`#${containerId} .kv-row`).forEach((row) => {
    const key = row.querySelector('.kv-key').value.trim();
    const value = row.querySelector('.kv-value').value;
    if (key) values.push([key, value]);
  });
  return values;
}

function collectHeaders() {
  const headers = {};
  collectKV('header-rows').forEach(([key, value]) => {
    headers[key] = value;
  });
  return headers;
}

function parsePathArgs(path) {
  const args = [];
  path.replace(/\{([^}?]+)(\?)?\}/g, (_, name, optional) => {
    args.push({ name, optional: Boolean(optional) });
    return '';
  });
  return args;
}

function ruleHelp(rule = {}) {
  const parts = [];
  if (rule.type) parts.push(`${rule.type}: ${describe(rule.type)}`);
  if (rule.required) parts.push(t('required'));
  if (rule.default) parts.push(`${t('default')}: ${rule.default}`);
  if (rule.min !== undefined && rule.min !== null) parts.push(`min: ${rule.min}`);
  if (rule.max !== undefined && rule.max !== null) parts.push(`max: ${rule.max}`);
  if (rule.min_length !== undefined && rule.min_length !== null) parts.push(`min_length: ${rule.min_length}`);
  if (rule.max_length !== undefined && rule.max_length !== null) parts.push(`max_length: ${rule.max_length}`);
  if (rule.regex) parts.push(`regex: ${rule.regex}`);
  if (rule.allowed && rule.allowed.length) parts.push(`allowed: ${rule.allowed.join(', ')}`);
  if (rule.equals) parts.push(`equals: ${rule.equals}`);
  if (rule.contains) parts.push(`contains: ${rule.contains}`);
  return parts.join(' · ') || t('empty');
}

function connectEvents() {
  const stream = new EventSource('api/events');
  const markConnected = () => {
    $('stream-status').textContent = t('streamConnected');
  };
  stream.onopen = markConnected;
  stream.addEventListener('ready', markConnected);
  stream.addEventListener('ping', markConnected);
  stream.onmessage = (message) => {
    markConnected();
    if (state.paused) return;
    state.events.unshift(JSON.parse(message.data));
    state.events = state.events.slice(0, state.maxEvents);
    renderEvents();
  };
  stream.onerror = () => {
    $('stream-status').textContent = t('streamDisconnected');
    if (!state.events.length) $('events').textContent = t('streamDisconnected');
  };
}

function renderEvents() {
  const filter = $('filter').value.trim().toLowerCase();
  const events = state.events.filter((event) => {
    const text = `${event.request_id} ${event.route || ''} ${event.path} ${event.outcome}`.toLowerCase();
    return !filter || text.includes(filter);
  });
  $('event-count').textContent = state.events.length;
  if (!events.length) {
    $('events').className = 'events empty';
    $('events').textContent = state.events.length ? t('noFilterEvents') : t('waitingRequests');
    return;
  }
  $('events').className = 'events';
  $('events').innerHTML = events.map(renderEvent).join('');
}

function renderEvent(event) {
  const statusClass = event.outcome === 'success'
    ? 'status-success'
    : event.outcome === 'validation_failed'
      ? 'status-validation'
      : 'status-failed';
  return `
    <article class="event">
      <strong class="${statusClass}">${renderValue(event.outcome, 'outcome')} · ${event.response_code}</strong>
      <div>${escapeHTML(event.method)} ${escapeHTML(event.path)} <span class="muted">${escapeHTML(event.raw_query || '')}</span></div>
      <dl class="mini-grid">
        <div><dt>${t('routeName')}</dt><dd>${escapeHTML(event.route || t('empty'))}</dd></div>
        <div><dt>${t('requestId')}</dt><dd class="mono">${escapeHTML(event.request_id)}</dd></div>
        <div><dt>${t('duration')}</dt><dd>${event.duration_ms}ms</dd></div>
        <div><dt>${t('source')}</dt><dd>${renderValue(event.source, 'source')}</dd></div>
        <div><dt>${t('clientIp')}</dt><dd>${escapeHTML(event.client_ip || t('empty'))}</dd></div>
      </dl>
      <details>
        <summary>${t('targetResults')}</summary>
        <div class="stack">${renderTargetResults(event.results || [])}</div>
      </details>
      <details>
        <summary>${t('bodyPreview')}</summary>
        <pre>${escapeHTML(event.body_preview || t('empty'))}</pre>
      </details>
      <details>
        <summary>${t('rawDetails')}</summary>
        <pre>${escapeHTML(JSON.stringify(event, null, 2))}</pre>
      </details>
    </article>
  `;
}

function renderTargetResults(results) {
  if (!results.length) return `<div class="muted">${t('empty')}</div>`;
  return results.map((result) => `
    <div class="info-card">
      <strong>${escapeHTML(result.target)}</strong>
      <div class="muted mono">${escapeHTML(result.url)}</div>
      <dl class="mini-grid">
        <div><dt>${t('status')}</dt><dd>${result.status_code}</dd></div>
        <div><dt>${t('successLabel')}</dt><dd>${renderValue(Boolean(result.success), 'boolean')}</dd></div>
        <div><dt>${t('errorLabel')}</dt><dd>${escapeHTML(result.error || t('empty'))}</dd></div>
      </dl>
    </div>
  `).join('');
}

async function sendTestRequest(event) {
  event.preventDefault();
  const query = new URLSearchParams(collectKV('query-rows')).toString();
  const payload = {
    method: $('test-method').value,
    path: $('url-preview').value.split('?')[0],
    query,
    headers: collectHeaders(),
    body: $('test-body').value,
    mode: $('test-mode').value,
    dry_run: $('test-mode').value === 'dry_run',
  };
  const response = await fetch('api/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload),
  });
  const data = await response.json();
  renderTestResult(data);
}

function renderTestResult(data) {
  if (data.dry_run && data.preview) {
    renderPreviewResult(data.preview);
    return;
  }
  const headers = Object.entries(data.headers || {}).flatMap(([key, values]) => (
    (values || []).map((value) => [key, value])
  ));
  $('test-result').className = 'result';
  $('test-result').innerHTML = `
    <h3>${t('testResponse')}</h3>
    <dl class="mini-grid">
      <div><dt>${t('status')}</dt><dd>${data.status_code}</dd></div>
      <div><dt>${t('truncated')}</dt><dd>${renderValue(Boolean(data.body_truncated), 'boolean')}</dd></div>
    </dl>
    <details open>
      <summary>${t('responseHeaders')}</summary>
      ${renderKVList(headers)}
    </details>
    <details open>
      <summary>${t('responseBody')}</summary>
      <pre>${escapeHTML(data.body || t('empty'))}</pre>
    </details>
  `;
}

function renderPreviewResult(preview) {
  $('test-result').className = 'result';
  $('test-result').innerHTML = `
    <h3>${preview.success ? t('dryRunOk') : t('validationError')}</h3>
    <dl class="mini-grid">
      <div><dt>${t('requestId')}</dt><dd class="mono">${escapeHTML(preview.request_id)}</dd></div>
      <div><dt>${t('routeName')}</dt><dd>${escapeHTML(preview.route || t('empty'))}</dd></div>
      <div><dt>${t('method')}</dt><dd>${escapeHTML(preview.method)}</dd></div>
      <div><dt>${t('finalUrl')}</dt><dd class="mono">${escapeHTML(preview.path)}${preview.raw_query ? `?${escapeHTML(preview.raw_query)}` : ''}</dd></div>
      <div><dt>${t('successLabel')}</dt><dd>${renderValue(Boolean(preview.success), 'boolean')}</dd></div>
      <div><dt>${t('errorLabel')}</dt><dd>${escapeHTML(preview.error || t('empty'))}</dd></div>
    </dl>
    <details open>
      <summary>${t('previewTargets')}</summary>
      <div class="stack">${renderPreviewTargets(preview.targets || [])}</div>
    </details>
    <details>
      <summary>${t('bodyPreview')}</summary>
      <pre>${escapeHTML(preview.body_preview || t('empty'))}</pre>
    </details>
  `;
}

function renderPreviewTargets(targets) {
  if (!targets.length) return `<div class="muted">${t('empty')}</div>`;
  return targets.map((target) => `
    <div class="info-card">
      <strong>${escapeHTML(target.target)}</strong>
      <div class="muted mono">${escapeHTML(target.url)}</div>
      <details>
        <summary>${t('headers')}</summary>
        ${renderHeaderObject(target.headers || {})}
      </details>
    </div>
  `).join('');
}

function renderHeaderObject(headers) {
  const rows = Object.entries(headers).flatMap(([key, values]) => (
    (values || []).map((value) => [key, value])
  ));
  return renderKVList(rows);
}

function renderKVList(rows) {
  if (!rows.length) return `<div class="muted">${t('empty')}</div>`;
  return `
    <dl class="kv-display">
      ${rows.map(([key, value]) => `<div><dt>${escapeHTML(key)}</dt><dd>${escapeHTML(value)}</dd></div>`).join('')}
    </dl>
  `;
}

function buildCurlCommand() {
  updateURLPreview();
  const method = $('test-method').value;
  const absoluteURL = new URL($('url-preview').value, window.location.origin).toString();
  const lines = [`curl -X ${shellQuote(method)} ${shellQuote(absoluteURL)}`];
  Object.entries(collectHeaders()).forEach(([key, value]) => {
    lines.push(`  -H ${shellQuote(`${key}: ${value}`)}`);
  });
  const body = $('test-body').value;
  if (body) {
    lines.push(`  --data ${shellQuote(body)}`);
  }
  return lines.map((line, index) => (index === 0 ? line : `  ${line.trim()}`)).join(' \\\n');
}

function renderCurlCommand() {
  const curl = buildCurlCommand();
  $('curl-output').classList.remove('hidden', 'empty');
  $('curl-text').textContent = curl;
  $('copy-status').textContent = '';
}

function shellQuote(value) {
  return `'${String(value).replaceAll("'", "'\"'\"'")}'`;
}

async function copyCurl() {
  try {
    await navigator.clipboard.writeText($('curl-text').textContent);
    $('copy-status').textContent = t('copied');
  } catch {
    $('copy-status').textContent = t('copyFailed');
  }
}

function setupControls() {
  $('language').addEventListener('change', (event) => {
    state.language = event.target.value;
    localStorage.setItem('fanout-ui-language', state.language);
    applyI18n();
    renderRoutes();
    selectTestRoute(state.selectedRouteIndex);
    renderEvents();
  });
  $('test-route').addEventListener('change', (event) => selectTestRoute(Number(event.target.value)));
  $('test-form').addEventListener('submit', sendTestRequest);
  $('toggle-routes').addEventListener('change', (event) => {
    state.showRoutes = event.target.checked;
    localStorage.setItem('fanout-ui-show-routes', String(state.showRoutes));
    applySectionVisibility();
  });
  $('toggle-test').addEventListener('change', (event) => {
    state.showTest = event.target.checked;
    localStorage.setItem('fanout-ui-show-test', String(state.showTest));
    applySectionVisibility();
  });
  $('add-query').addEventListener('click', () => addKVRow('query-rows'));
  $('add-header').addEventListener('click', () => addKVRow('header-rows'));
  $('json-example').addEventListener('click', () => {
    $('test-body').value = JSON.stringify({ hello: 'world' }, null, 2);
  });
  $('clear-body').addEventListener('click', () => {
    $('test-body').value = '';
  });
  $('generate-curl').addEventListener('click', renderCurlCommand);
  $('copy-curl').addEventListener('click', copyCurl);
  $('pause-live').addEventListener('click', () => {
    state.paused = !state.paused;
    $('pause-live').textContent = state.paused ? t('resumeLive') : t('pauseLive');
  });
  $('clear-events').addEventListener('click', () => {
    state.events = [];
    renderEvents();
  });
  $('filter').addEventListener('input', renderEvents);
  setInterval(() => {
    if ($('auto-refresh').checked) window.location.reload();
  }, 30000);
}

function localizeOutcome(outcome) {
  const values = {
    en: {
      success: 'success',
      validation_failed: 'validation failed',
      forward_failed: 'forward failed',
      route_not_found: 'route not found',
      body_too_large: 'body too large',
    },
    ru: {
      success: 'успех',
      validation_failed: 'ошибка валидации',
      forward_failed: 'ошибка пересылки',
      route_not_found: 'роут не найден',
      body_too_large: 'body слишком большой',
    },
  };
  return values[state.language][outcome] || outcome;
}

function escapeHTML(value) {
  return String(value ?? '')
    .replaceAll('&', '&amp;')
    .replaceAll('<', '&lt;')
    .replaceAll('>', '&gt;')
    .replaceAll('"', '&quot;')
    .replaceAll("'", '&#039;');
}

function escapeAttr(value) {
  return escapeHTML(value);
}

setupControls();
applyI18n();
loadRoutes().catch((err) => {
  $('routes').textContent = err.message;
});
connectEvents();
