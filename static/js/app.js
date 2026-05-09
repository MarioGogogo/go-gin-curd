const logArea = document.getElementById('log-area');

// ===== CRUD 状态 =====
let tablesData = [];
let currentTable = '';
let currentPage = 1;
const pageSize = 10;
let totalRecords = 0;
let editingId = null;
let deletingId = null;
let currentFields = [];
let currentRecords = [];

// ===== 日志与工具函数 =====

function clearLogs() {
    logArea.innerHTML = '';
}

function addLog(type, message) {
    const div = document.createElement('div');
    div.className = 'log-item log-' + type;
    div.textContent = message;
    logArea.appendChild(div);
    logArea.scrollTop = logArea.scrollHeight;
}

function setLoading(btn, loading) {
    if (loading) {
        btn.disabled = true;
        btn._text = btn.textContent;
        btn.textContent = '执行中...';
    } else {
        btn.disabled = false;
        btn.textContent = btn._text || btn.textContent;
    }
}

// ===== 初始化项目 =====

// 页面加载时自动尝试加载表列表（如果已初始化过）
loadTables();

function initProject() {
    const btn = document.getElementById('btn-init');
    const config = {
        pgsql1: {
            host: document.getElementById('pgsql1-host').value,
            user: document.getElementById('pgsql1-user').value,
            password: document.getElementById('pgsql1-password').value,
            db_name: document.getElementById('pgsql1-db').value
        }
    };

    setLoading(btn, true);
    clearLogs();
    addLog('info', '开始连接数据库并初始化...');

    fetch('/api/init', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(config)
    })
        .then(res => res.json())
        .then(data => {
            if (data.data && Array.isArray(data.data)) {
                clearLogs();
                data.data.forEach(log => addLog(log.type, log.message));
            }
            if (data.code !== 0) {
                addLog('error', '操作失败: ' + data.message);
            } else {
                loadTables();
            }
        })
        .catch(err => addLog('error', '网络请求失败: ' + err.message))
        .finally(() => setLoading(btn, false));
}

function clearCache() {
    const btn = document.getElementById('btn-cache');
    setLoading(btn, true);
    addLog('info', '正在清除本地缓存...');

    fetch('/api/clear-cache', { method: 'POST' })
        .then(res => res.json())
        .then(data => {
            if (data.code === 0 && data.data) {
                data.data.forEach(log => addLog(log.type, log.message));
            }
            addLog('success', '缓存清除完成。');
        })
        .catch(err => addLog('error', '请求失败: ' + err.message))
        .finally(() => setLoading(btn, false));
}

// ===== CRUD 面板 =====

function loadTables() {
    fetch('/api/tables')
        .then(res => res.json())
        .then(data => {
            if (data.code !== 0) {
                return;
            }
            tablesData = data.data || [];
            const select = document.getElementById('crud-table');
            if (!select) return;
            select.innerHTML = '<option value="">-- 请选择 --</option>';
            tablesData.forEach(t => {
                const opt = document.createElement('option');
                opt.value = t.name;
                opt.textContent = t.label || t.name;
                select.appendChild(opt);
            });
        })
        .catch(() => {});
}

function onTableChange() {
    currentTable = document.getElementById('crud-table').value;
    currentPage = 1;
    if (!currentTable) {
        currentFields = [];
        renderEmptyTable();
        return;
    }
    const tableInfo = tablesData.find(t => t.name === currentTable);
    currentFields = tableInfo ? tableInfo.fields : [];
    queryRecords();
}

function queryRecords() {
    if (!currentTable) { addLog('error', '请先选择表'); return; }
    const search = document.getElementById('crud-search').value.trim();

    fetch('/api/crud/query', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ table: currentTable, page: currentPage, size: pageSize, search: search })
    })
        .then(res => res.json())
        .then(data => {
            if (data.code !== 0) {
                addLog('error', '查询失败: ' + data.message);
                return;
            }
            renderTable(data.data.list);
            renderPagination(data.data.total, data.data.page, data.data.size);
        });
}

function renderTable(records) {
    const thead = document.getElementById('crud-thead');
    const tbody = document.getElementById('crud-tbody');

    // 表头
    let headerHtml = '<tr>';
    currentFields.forEach(f => {
        if (f.hidden) return;
        headerHtml += '<th>' + f.label + '</th>';
    });
    headerHtml += '<th>操作</th></tr>';
    thead.innerHTML = headerHtml;

    // 表体
    if (!records || records.length === 0) {
        tbody.innerHTML = '<tr><td colspan="99" class="crud-empty">暂无数据</td></tr>';
        currentRecords = [];
        return;
    }

    currentRecords = records;
    let bodyHtml = '';
    records.forEach(row => {
        bodyHtml += '<tr>';
        currentFields.forEach(f => {
            if (f.hidden) return;
            let val = row[f.name];
            if (f.type === 'time' && val) val = val.replace('T', ' ').substring(0, 19);
            bodyHtml += '<td title="' + (val != null ? val : '') + '">' + (val != null && val !== '' ? val : '-') + '</td>';
        });
        bodyHtml += '<td class="crud-actions">';
        bodyHtml += '<button class="btn-link btn-edit" onclick="openEditModal(' + row.id + ')">编辑</button>';
        bodyHtml += '<button class="btn-link btn-del" onclick="openDeleteModal(' + row.id + ')">删除</button>';
        bodyHtml += '</td></tr>';
    });
    tbody.innerHTML = bodyHtml;
}

function renderEmptyTable() {
    document.getElementById('crud-thead').innerHTML = '<tr></tr>';
    document.getElementById('crud-tbody').innerHTML = '<tr><td colspan="99" class="crud-empty">请先初始化项目并选择表</td></tr>';
    document.getElementById('pagination-info').textContent = '';
}

function renderPagination(total, page, size) {
    totalRecords = total;
    currentPage = page;
    const totalPages = Math.ceil(total / size) || 1;
    document.getElementById('pagination-info').textContent = '第 ' + page + '/' + totalPages + ' 页，共 ' + total + ' 条';
}

function changePage(delta) {
    const totalPages = Math.ceil(totalRecords / pageSize) || 1;
    const newPage = currentPage + delta;
    if (newPage < 1 || newPage > totalPages) return;
    currentPage = newPage;
    queryRecords();
}

// ===== 弹窗操作 =====

function openCreateModal() {
    if (!currentTable) {
        alert('请先选择一张表');
        return;
    }
    editingId = null;
    document.getElementById('modal-title').textContent = '新增记录';
    renderModalForm({});
    document.getElementById('modal-overlay').style.display = 'flex';
}

function openEditModal(id) {
    const record = currentRecords.find(r => r.id === id);
    if (!record) { addLog('error', '未找到记录'); return; }
    editingId = id;
    document.getElementById('modal-title').textContent = '编辑记录';
    renderModalForm(record);
    document.getElementById('modal-overlay').style.display = 'flex';
}

function renderModalForm(data) {
    const body = document.getElementById('modal-body');
    let html = '';
    currentFields.forEach(f => {
        if (!f.editable) return;
        const val = data[f.name] || '';
        const inputType = f.name === 'password' ? 'password' : 'text';
        html += '<div class="form-group">';
        html += '<label>' + f.label + '</label>';
        html += '<input type="' + inputType + '" id="modal-field-' + f.name + '" value="' + val + '" placeholder="请输入' + f.label + '">';
        html += '</div>';
    });
    body.innerHTML = html;
}

function closeModal() {
    document.getElementById('modal-overlay').style.display = 'none';
}

function submitModal() {
    if (!currentTable) return;
    const fields = {};
    currentFields.forEach(f => {
        if (!f.editable) return;
        const input = document.getElementById('modal-field-' + f.name);
        if (input) fields[f.name] = input.value;
    });

    const url = editingId ? '/api/crud/update' : '/api/crud/create';
    const body = editingId
        ? { table: currentTable, id: editingId, fields: fields }
        : { table: currentTable, fields: fields };

    fetch(url, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(body)
    })
        .then(res => res.json())
        .then(data => {
            if (data.code === 0) {
                addLog('success', editingId ? '更新成功' : '新增成功');
                closeModal();
                queryRecords();
            } else {
                addLog('error', '操作失败: ' + data.message);
            }
        });
}

function openDeleteModal(id) {
    deletingId = id;
    document.getElementById('delete-overlay').style.display = 'flex';
}

function closeDeleteModal() {
    document.getElementById('delete-overlay').style.display = 'none';
}

function confirmDelete() {
    fetch('/api/crud/delete', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ table: currentTable, id: deletingId })
    })
        .then(res => res.json())
        .then(data => {
            if (data.code === 0) {
                addLog('success', '删除成功');
                closeDeleteModal();
                queryRecords();
            } else {
                addLog('error', '删除失败: ' + data.message);
            }
        });
}
