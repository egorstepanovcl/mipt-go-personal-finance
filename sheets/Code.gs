function onOpen() {
  SpreadsheetApp.getUi().createMenu('Финансы')
    .addItem('Подключить API', 'configure')
    .addItem('Создать листы', 'setup')
    .addItem('Сохранить бюджет', 'saveBudget')
    .addItem('Добавить расход', 'saveExpense')
    .addItem('Обновить отчёт', 'refreshReport')
    .addToUi();
}

function setup() {
  const book = SpreadsheetApp.getActive();
  const examples = {
    'Бюджеты': [['Категория', 'Лимит, коп.'], ['Кафе', 100000]],
    'Расходы': [['Дата', 'Категория', 'Сумма, коп.', 'Описание', 'ID'],
                ['2026-12-10', 'Кафе', 25000, 'Обед', '']],
    'Отчёт': [['С', 'По'], ['2026-12-01', '2026-12-31']]
  };
  for (const [name, rows] of Object.entries(examples)) {
    if (book.getSheetByName(name)) continue;
    const sheet = book.insertSheet(name);
    sheet.getRange(1, 1, 2, rows[0].length).setValues(rows);
    sheet.getRange(1, 1, 1, rows[0].length).setFontWeight('bold');
    sheet.setFrozenRows(1);
    sheet.autoResizeColumns(1, rows[0].length);
  }
}

function api(path, body, settings = PropertiesService.getUserProperties().getProperties()) {
  const {API_URL, TOKEN} = settings;
  if (!API_URL || !API_URL.startsWith('https://') || !TOKEN) {
    throw new Error('Укажите HTTPS-адрес и токен в меню «Финансы».');
  }
  const options = {
    headers: {
      Authorization: 'Bearer ' + TOKEN,
      'ngrok-skip-browser-warning': '1'
    },
    muteHttpExceptions: true,
    followRedirects: false
  };
  if (body) Object.assign(options, {
    method: 'post', contentType: 'application/json', payload: JSON.stringify(body)
  });
  const response = UrlFetchApp.fetch(API_URL + '/api/' + path, options);
  const status = response.getResponseCode();
  if (status === 401) throw new Error('JWT недействителен. Получите новый токен и подключите API заново.');
  let data;
  try {
    data = JSON.parse(response.getContentText());
  } catch {
    throw new Error('Вместо JSON получен ответ HTTP ' + status + '. Уточните адрес Gateway и состояние туннеля.');
  }
  if (status >= 300) throw new Error(data.error || 'Ошибка API: HTTP ' + status);
  return data;
}

function configure() {
  const ui = SpreadsheetApp.getUi();
  const address = ui.prompt('HTTPS-адрес Gateway без /api');
  if (address.getSelectedButton() !== ui.Button.OK) return;
  const url = address.getResponseText().trim().replace(/\/+$/, '');
  if (!/^https:\/\/[^/?#\s]+$/.test(url)) throw new Error('Укажите адрес вида https://example.com');
  const token = ui.prompt('JWT без префикса Bearer');
  if (token.getSelectedButton() !== ui.Button.OK) return;
  const settings = {API_URL: url, TOKEN: token.getResponseText().trim()};
  const budgets = api('budgets', null, settings);
  if (!Array.isArray(budgets)) throw new Error('Gateway не вернул список бюджетов');
  PropertiesService.getUserProperties().setProperties(settings);
  SpreadsheetApp.getActive().toast('API подключён');
}

function selectedRow(name, width) {
  const cell = SpreadsheetApp.getActiveRange();
  if (cell.getSheet().getName() !== name || cell.getRow() < 2 || cell.getNumRows() !== 1) {
    throw new Error('Выберите одну строку данных на листе «' + name + '».');
  }
  return cell.getSheet().getRange(cell.getRow(), 1, 1, width);
}

function dateString(value) {
  const zone = SpreadsheetApp.getActive().getSpreadsheetTimeZone();
  return value instanceof Date ? Utilities.formatDate(value, zone, 'yyyy-MM-dd') : String(value);
}

function saveBudget() {
  const [category, limit] = selectedRow('Бюджеты', 2).getValues()[0];
  api('budgets', {category, limit});
  SpreadsheetApp.getActive().toast('Бюджет сохранён');
}

function saveExpense() {
  const row = selectedRow('Расходы', 5);
  const [date, category, amount, description, id] = row.getValues()[0];
  if (id) throw new Error('Расход уже сохранён');
  const saved = api('transactions', {date: dateString(date), category, amount, description});
  row.getCell(1, 5).setValue(saved.id);
}

function refreshReport() {
  const sheet = SpreadsheetApp.getActive().getSheetByName('Отчёт');
  const [from, to] = sheet.getRange('A2:B2').getValues()[0].map(dateString);
  const report = api('reports/summary?from=' + encodeURIComponent(from) + '&to=' + encodeURIComponent(to));
  const rows = report.categories.map(c => [
    c.category.startsWith('=') ? "'" + c.category : c.category, c.amount, c.budget_percent ?? ''
  ]);
  rows.unshift(['Категория', 'Расходы, коп.', 'Бюджет, %']);
  rows.push(['Всего', report.total, '']);
  sheet.getRange('A4:C').clearContent();
  sheet.getRange(4, 1, rows.length, 3).setValues(rows);
  sheet.autoResizeColumns(1, 3);
}
