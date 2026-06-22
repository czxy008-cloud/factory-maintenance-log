const API_BASE = '/api/v1';

const STATUS_MAP = {
    1: { label: '运行中', class: 'badge-running' },
    2: { label: '停机', class: 'badge-stopped' },
    3: { label: '维修中', class: 'badge-repairing' },
    4: { label: '报废', class: 'badge-scrapped' },
};

const WO_STATUS_MAP = {
    pending: { label: '待派单', class: 'badge-pending' },
    assigned: { label: '已派单', class: 'badge-assigned' },
    in_progress: { label: '进行中', class: 'badge-in_progress' },
    completed: { label: '已完成', class: 'badge-completed' },
    closed: { label: '已关闭', class: 'badge-closed' },
};

const WO_TYPE_MAP = {
    preventive: { label: '预防性保养', class: 'badge-preventive' },
    corrective: { label: '故障维修', class: 'badge-corrective' },
};

const PRIORITY_MAP = {
    1: { label: '紧急', class: 'badge-urgent' },
    2: { label: '普通', class: 'badge-normal' },
    3: { label: '低优先', class: 'badge-low' },
};

const PLAN_TYPE_MAP = {
    running_hours: '按运行小时',
    daily: '按天',
    weekly: '按周',
    monthly: '按月',
    quarterly: '按季度',
    yearly: '按年',
};

let healthChart = null;
let faultTrendChart = null;

async function api(method, path, body) {
    const opts = {
        method,
        headers: { 'Content-Type': 'application/json' },
    };
    if (body) opts.body = JSON.stringify(body);
    const res = await fetch(API_BASE + path, opts);
    return res.json();
}

function badge(text, cls) {
    return `<span class="badge ${cls}">${text}</span>`;
}

function healthBar(score) {
    let color = '#34a853';
    if (score < 50) color = '#ea4335';
    else if (score < 70) color = '#fbbc04';
    else if (score < 90) color = '#4285f4';
    return `${score}<div class="health-bar"><div class="health-bar-fill" style="width:${score}%;background:${color}"></div></div>`;
}

function formatDate(d) {
    if (!d) return '-';
    return d.substring(0, 19).replace('T', ' ');
}

// Navigation
document.querySelectorAll('.nav-item').forEach(item => {
    item.addEventListener('click', () => {
        document.querySelectorAll('.nav-item').forEach(n => n.classList.remove('active'));
        item.classList.add('active');
        const page = item.dataset.page;
        document.querySelectorAll('.page').forEach(p => p.classList.remove('active'));
        document.getElementById('page-' + page).classList.add('active');

        const titles = {
            dashboard: '设备健康度仪表盘',
            equipment: '设备台账管理',
            plans: '预防性维护计划',
            workorders: '维修工单管理',
            spareparts: '备件管理',
        };
        document.getElementById('page-title').textContent = titles[page] || '';

        if (page === 'dashboard') loadDashboard();
        else if (page === 'equipment') loadEquipment();
        else if (page === 'plans') loadPlans();
        else if (page === 'workorders') loadWorkOrders();
        else if (page === 'spareparts') loadSpareParts();
    });
});

// Dashboard
async function loadDashboard() {
    const res = await api('GET', '/dashboard/stats');
    if (res.code !== 0) return;
    const s = res.data;

    document.getElementById('stat-total').textContent = s.total_equipment;
    document.getElementById('stat-running').textContent = s.running_equipment;
    document.getElementById('stat-stopped').textContent = s.stopped_equipment;
    document.getElementById('stat-repairing').textContent = s.repairing_equipment;
    document.getElementById('stat-pending').textContent = s.pending_work_orders;
    document.getElementById('stat-health').textContent = s.avg_health_score.toFixed(1);

    renderHealthChart(s.health_distribution || []);
    renderFaultTrendChart(s.fault_trend || []);
    renderHealthTable(s.equipment_health || []);
}

function renderHealthChart(data) {
    const ctx = document.getElementById('healthChart').getContext('2d');
    if (healthChart) healthChart.destroy();

    const labels = ['90-100', '70-89', '50-69', '0-49'];
    const counts = labels.map(range => {
        const item = data.find(d => d.range === range);
        return item ? item.count : 0;
    });
    const colors = ['#34a853', '#4285f4', '#fbbc04', '#ea4335'];

    healthChart = new Chart(ctx, {
        type: 'doughnut',
        data: {
            labels: ['优秀(90-100)', '良好(70-89)', '一般(50-69)', '较差(0-49)'],
            datasets: [{
                data: counts,
                backgroundColor: colors,
                borderWidth: 0,
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: { position: 'bottom', labels: { padding: 16, usePointStyle: true } },
            },
        },
    });
}

function renderFaultTrendChart(data) {
    const ctx = document.getElementById('faultTrendChart').getContext('2d');
    if (faultTrendChart) faultTrendChart.destroy();

    const labels = data.map(d => d.date);
    const counts = data.map(d => d.count);

    faultTrendChart = new Chart(ctx, {
        type: 'line',
        data: {
            labels,
            datasets: [{
                label: '故障工单数',
                data: counts,
                borderColor: '#ea4335',
                backgroundColor: 'rgba(234,67,53,0.1)',
                fill: true,
                tension: 0.3,
                pointRadius: 3,
                pointBackgroundColor: '#ea4335',
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            scales: {
                y: { beginAtZero: true, ticks: { stepSize: 1 } },
                x: { ticks: { maxRotation: 45 } },
            },
            plugins: {
                legend: { display: false },
            },
        },
    });
}

function renderHealthTable(data) {
    const tbody = document.querySelector('#health-table tbody');
    tbody.innerHTML = data.map(e => `
        <tr>
            <td>${e.code}</td>
            <td>${e.name}</td>
            <td>${healthBar(e.health_score)}</td>
            <td>${badge(STATUS_MAP[e.status]?.label || '未知', STATUS_MAP[e.status]?.class || '')}</td>
            <td>${e.running_hours.toFixed(1)}</td>
            <td>${e.responsible_person || '-'}</td>
        </tr>
    `).join('');
}

// Equipment
let eqPage = 1;
async function loadEquipment(page) {
    if (page) eqPage = page;
    const keyword = document.getElementById('eq-search')?.value || '';
    const status = document.getElementById('eq-status-filter')?.value || '';
    let url = `/equipment?page=${eqPage}&page_size=15`;
    if (keyword) url += `&keyword=${encodeURIComponent(keyword)}`;
    if (status) url += `&status=${status}`;

    const res = await api('GET', url);
    if (res.code !== 0) return;

    const tbody = document.querySelector('#equipment-table tbody');
    tbody.innerHTML = res.data.map(e => `
        <tr>
            <td>${e.code}</td>
            <td>${e.name}</td>
            <td>${e.model}</td>
            <td>${e.location || '-'}</td>
            <td>${e.responsible_person || '-'}</td>
            <td>${badge(STATUS_MAP[e.status]?.label || '未知', STATUS_MAP[e.status]?.class || '')}</td>
            <td>${healthBar(e.health_score)}</td>
            <td>${e.running_hours.toFixed(1)}</td>
            <td class="actions-cell">
                <button class="btn btn-sm btn-primary" onclick="editEquipment(${e.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deleteEquipment(${e.id})">删除</button>
            </td>
        </tr>
    `).join('');

    renderPagination('eq-pagination', res.total, res.page, res.page_size, loadEquipment);
}

document.getElementById('eq-search')?.addEventListener('input', () => loadEquipment(1));
document.getElementById('eq-status-filter')?.addEventListener('change', () => loadEquipment(1));

function showEquipmentForm(eq) {
    const isEdit = !!eq;
    const title = isEdit ? '编辑设备' : '新增设备';
    const html = `
        <div class="form-group"><label>设备编号</label><input id="f-code" value="${eq?.code || ''}" ${isEdit ? 'disabled' : ''}></div>
        <div class="form-group"><label>设备名称</label><input id="f-name" value="${eq?.name || ''}"></div>
        <div class="form-group"><label>设备型号</label><input id="f-model" value="${eq?.model || ''}"></div>
        <div class="form-group"><label>制造商</label><input id="f-manufacturer" value="${eq?.manufacturer || ''}"></div>
        <div class="form-group"><label>出厂日期</label><input id="f-factory-date" type="date" value="${eq?.factory_date?.substring(0,10) || ''}"></div>
        <div class="form-group"><label>安装日期</label><input id="f-install-date" type="date" value="${eq?.install_date?.substring(0,10) || ''}"></div>
        <div class="form-group"><label>安装位置</label><input id="f-location" value="${eq?.location || ''}"></div>
        <div class="form-group"><label>责任人</label><input id="f-responsible" value="${eq?.responsible_person || ''}"></div>
        <div class="form-group"><label>设备状态</label>
            <select id="f-status">
                <option value="1" ${eq?.status===1?'selected':''}>运行中</option>
                <option value="2" ${eq?.status===2?'selected':''}>停机</option>
                <option value="3" ${eq?.status===3?'selected':''}>维修中</option>
                <option value="4" ${eq?.status===4?'selected':''}>报废</option>
            </select>
        </div>
        <div class="form-group"><label>备注</label><textarea id="f-remark">${eq?.remark || ''}</textarea></div>
        <div class="form-actions">
            <button class="btn btn-secondary" onclick="closeModal()">取消</button>
            <button class="btn btn-primary" onclick="saveEquipment(${eq?.id || 0})">保存</button>
        </div>
    `;
    openModal(title, html);
}

async function saveEquipment(id) {
    const body = {
        code: document.getElementById('f-code').value,
        name: document.getElementById('f-name').value,
        model: document.getElementById('f-model').value,
        manufacturer: document.getElementById('f-manufacturer').value,
        factory_date: document.getElementById('f-factory-date').value,
        install_date: document.getElementById('f-install-date').value,
        location: document.getElementById('f-location').value,
        responsible_person: document.getElementById('f-responsible').value,
        status: parseInt(document.getElementById('f-status').value),
        remark: document.getElementById('f-remark').value,
    };
    const method = id ? 'PUT' : 'POST';
    const path = id ? `/equipment/${id}` : '/equipment';
    const res = await api(method, path, body);
    if (res.code === 0) { closeModal(); loadEquipment(); }
    else alert(res.message);
}

async function editEquipment(id) {
    const res = await api('GET', `/equipment/${id}`);
    if (res.code === 0) showEquipmentForm(res.data);
}

async function deleteEquipment(id) {
    if (!confirm('确定要删除此设备吗？')) return;
    await api('DELETE', `/equipment/${id}`);
    loadEquipment();
}

// Maintenance Plans
let planPage = 1;
async function loadPlans(page) {
    if (page) planPage = page;
    const status = document.getElementById('plan-status-filter')?.value || '';
    let url = `/maintenance-plans?page=${planPage}&page_size=15`;
    if (status) url += `&status=${status}`;

    const res = await api('GET', url);
    if (res.code !== 0) return;

    const tbody = document.querySelector('#plans-table tbody');
    tbody.innerHTML = res.data.map(p => `
        <tr>
            <td>${p.plan_name}</td>
            <td>${p.equipment?.name || p.equipment_id}</td>
            <td>${PLAN_TYPE_MAP[p.plan_type] || p.plan_type}</td>
            <td>${p.cycle_interval}</td>
            <td>${formatDate(p.next_execution_at)}</td>
            <td>${badge(p.status === 1 ? '启用' : p.status === 2 ? '停用' : '已完成', p.status === 1 ? 'badge-active' : 'badge-inactive')}</td>
            <td>${p.auto_generate ? '✅' : '❌'}</td>
            <td class="actions-cell">
                <button class="btn btn-sm btn-primary" onclick="editPlan(${p.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deletePlan(${p.id})">删除</button>
            </td>
        </tr>
    `).join('');

    renderPagination('plan-pagination', res.total, res.page, res.page_size, loadPlans);
}

document.getElementById('plan-status-filter')?.addEventListener('change', () => loadPlans(1));

function showPlanForm(plan) {
    const isEdit = !!plan;
    const html = `
        <div class="form-group"><label>计划名称</label><input id="f-pname" value="${plan?.plan_name || ''}"></div>
        <div class="form-group"><label>设备ID</label><input id="f-peid" type="number" value="${plan?.equipment_id || ''}" ${isEdit ? 'disabled' : ''}></div>
        <div class="form-group"><label>周期类型</label>
            <select id="f-ptype">
                ${Object.entries(PLAN_TYPE_MAP).map(([k,v]) => `<option value="${k}" ${plan?.plan_type===k?'selected':''}>${v}</option>`).join('')}
            </select>
        </div>
        <div class="form-group"><label>周期间隔</label><input id="f-pinterval" type="number" value="${plan?.cycle_interval || 1}" min="1"></div>
        <div class="form-group"><label>运行小时触发阈值(仅运行小时类型)</label><input id="f-phours" type="number" step="0.01" value="${plan?.running_hours_trigger || ''}"></div>
        <div class="form-group"><label>保养内容描述</label><textarea id="f-pdesc">${plan?.description || ''}</textarea></div>
        <div class="form-group"><label>预计耗时(分钟)</label><input id="f-pduration" type="number" value="${plan?.estimated_duration || ''}"></div>
        <div class="form-group"><label>自动生成工单</label>
            <select id="f-pauto"><option value="true" ${plan?.auto_generate!==false?'selected':''}>是</option><option value="false" ${plan?.auto_generate===false?'selected':''}>否</option></select>
        </div>
        <div class="form-actions">
            <button class="btn btn-secondary" onclick="closeModal()">取消</button>
            <button class="btn btn-primary" onclick="savePlan(${plan?.id || 0})">保存</button>
        </div>
    `;
    openModal(isEdit ? '编辑保养计划' : '新增保养计划', html);
}

async function savePlan(id) {
    const body = {
        plan_name: document.getElementById('f-pname').value,
        equipment_id: parseInt(document.getElementById('f-peid').value),
        plan_type: document.getElementById('f-ptype').value,
        cycle_interval: parseInt(document.getElementById('f-pinterval').value),
        running_hours_trigger: parseFloat(document.getElementById('f-phours').value) || 0,
        description: document.getElementById('f-pdesc').value,
        estimated_duration: parseInt(document.getElementById('f-pduration').value) || 0,
        auto_generate: document.getElementById('f-pauto').value === 'true',
    };
    const method = id ? 'PUT' : 'POST';
    const path = id ? `/maintenance-plans/${id}` : '/maintenance-plans';
    const res = await api(method, path, body);
    if (res.code === 0) { closeModal(); loadPlans(); }
    else alert(res.message);
}

async function editPlan(id) {
    const res = await api('GET', `/maintenance-plans/${id}`);
    if (res.code === 0) showPlanForm(res.data);
}

async function deletePlan(id) {
    if (!confirm('确定要删除此保养计划吗？')) return;
    await api('DELETE', `/maintenance-plans/${id}`);
    loadPlans();
}

async function triggerPlanCheck() {
    const res = await api('POST', '/maintenance-plans/trigger-check');
    if (res.code === 0) {
        alert(`检查完成，新生成 ${res.data.generated_count} 个工单`);
        loadPlans();
    } else {
        alert('检查失败: ' + res.message);
    }
}

// Work Orders
let woPage = 1;
async function loadWorkOrders(page) {
    if (page) woPage = page;
    const status = document.getElementById('wo-status-filter')?.value || '';
    const type = document.getElementById('wo-type-filter')?.value || '';
    let url = `/work-orders?page=${woPage}&page_size=15`;
    if (status) url += `&status=${status}`;
    if (type) url += `&order_type=${type}`;

    const res = await api('GET', url);
    if (res.code !== 0) return;

    const tbody = document.querySelector('#workorders-table tbody');
    tbody.innerHTML = res.data.map(w => {
        const statusInfo = WO_STATUS_MAP[w.status] || { label: w.status, class: '' };
        const typeInfo = WO_TYPE_MAP[w.order_type] || { label: w.order_type, class: '' };
        const priInfo = PRIORITY_MAP[w.priority] || { label: w.priority, class: '' };
        let actions = '';
        if (w.status === 'pending') actions = `<button class="btn btn-sm btn-primary" onclick="assignOrder(${w.id})">派单</button>`;
        if (w.status === 'assigned') actions = `<button class="btn btn-sm btn-warning" onclick="startOrder(${w.id})">开始</button>`;
        if (w.status === 'in_progress') actions = `<button class="btn btn-sm btn-success" onclick="completeOrder(${w.id})">完成</button>`;
        if (w.status === 'completed') actions = `<button class="btn btn-sm btn-secondary" onclick="closeOrder(${w.id})">关闭</button>`;

        return `<tr>
            <td>${w.order_no}</td>
            <td>${w.equipment?.name || w.equipment_id}</td>
            <td>${badge(typeInfo.label, typeInfo.class)}</td>
            <td>${badge(priInfo.label, priInfo.class)}</td>
            <td>${badge(statusInfo.label, statusInfo.class)}</td>
            <td>${w.reporter_name || '-'}</td>
            <td>${w.assigned_to || '-'}</td>
            <td>${formatDate(w.created_at)}</td>
            <td class="actions-cell">
                <button class="btn btn-sm btn-primary" onclick="viewOrder(${w.id})">查看</button>
                ${actions}
            </td>
        </tr>`;
    }).join('');

    renderPagination('wo-pagination', res.total, res.page, res.page_size, loadWorkOrders);
}

document.getElementById('wo-status-filter')?.addEventListener('change', () => loadWorkOrders(1));
document.getElementById('wo-type-filter')?.addEventListener('change', () => loadWorkOrders(1));

function showWorkOrderForm(equipmentId) {
    const html = `
        <div class="form-group"><label>设备ID *</label><input id="f-woeid" type="number" value="${equipmentId || ''}"></div>
        <div class="form-group"><label>工单类型</label>
            <select id="f-wotype">
                <option value="corrective">故障维修</option>
                <option value="preventive">预防性保养</option>
            </select>
        </div>
        <div class="form-group"><label>优先级</label>
            <select id="f-wopri">
                <option value="1">紧急</option>
                <option value="2" selected>普通</option>
                <option value="3">低优先</option>
            </select>
        </div>
        <div class="form-group"><label>故障描述 *</label><textarea id="f-wodesc"></textarea></div>
        <div class="form-group">
            <label>故障照片</label>
            <div class="photo-upload-area" id="wo-photo-area">
                <div class="photo-add" onclick="document.getElementById('wo-photo-input').click()">
                    <span class="plus">+</span><span>添加照片</span>
                </div>
            </div>
            <input type="file" id="wo-photo-input" accept="image/*" multiple style="display:none">
            <div class="photo-hint" style="font-size:12px;color:#999;margin-top:6px;">支持 jpg/png/gif/webp 格式，最多6张</div>
        </div>
        <div class="form-group"><label>报修人</label><input id="f-woreporter"></div>
        <div class="form-group"><label>联系方式</label><input id="f-wocontact"></div>
        <div class="form-actions">
            <button class="btn btn-secondary" onclick="closeModal()">取消</button>
            <button class="btn btn-primary" onclick="saveWorkOrder()">提交报修</button>
        </div>
    `;
    openModal('故障报修', html);
    window._woPhotos = [];
    document.getElementById('wo-photo-input')?.addEventListener('change', handleWorkOrderPhotoUpload);
}

let _woPhotos = [];

async function handleWorkOrderPhotoUpload(e) {
    const files = Array.from(e.target.files);
    for (const file of files) {
        if (_woPhotos.length >= 6) {
            alert('最多上传6张照片');
            break;
        }
        await uploadWorkOrderPhoto(file);
    }
    e.target.value = '';
}

async function uploadWorkOrderPhoto(file) {
    const formData = new FormData();
    formData.append('file', file);
    try {
        const res = await fetch(API_BASE + '/upload/photo', {
            method: 'POST',
            body: formData,
        });
        const data = await res.json();
        if (data.code === 0) {
            _woPhotos.push(data.data.url);
            renderWorkOrderPhotos();
        } else {
            alert('上传失败: ' + data.message);
        }
    } catch (err) {
        alert('上传失败: ' + err.message);
    }
}

function renderWorkOrderPhotos() {
    const area = document.getElementById('wo-photo-area');
    if (!area) return;
    const addBtn = area.querySelector('.photo-add');
    area.querySelectorAll('.photo-item').forEach(e => e.remove());

    _woPhotos.forEach((url, index) => {
        const div = document.createElement('div');
        div.className = 'photo-item';
        div.innerHTML = `
            <img src="${url}" alt="photo">
            <button class="remove" onclick="removeWorkOrderPhoto(${index})">×</button>
        `;
        area.insertBefore(div, addBtn);
    });

    if (_woPhotos.length >= 6) {
        addBtn.style.display = 'none';
    } else {
        addBtn.style.display = 'flex';
    }
}

function removeWorkOrderPhoto(index) {
    _woPhotos.splice(index, 1);
    renderWorkOrderPhotos();
}

async function saveWorkOrder() {
    const body = {
        equipment_id: parseInt(document.getElementById('f-woeid').value),
        order_type: document.getElementById('f-wotype').value,
        priority: parseInt(document.getElementById('f-wopri').value),
        fault_description: document.getElementById('f-wodesc').value,
        fault_photos: _woPhotos || [],
        reporter_name: document.getElementById('f-woreporter').value,
        reporter_contact: document.getElementById('f-wocontact').value,
    };
    const res = await api('POST', '/work-orders', body);
    if (res.code === 0) { closeModal(); loadWorkOrders(); _woPhotos = []; }
    else alert(res.message);
}

async function assignOrder(id) {
    const person = prompt('请输入维修人员姓名:');
    if (!person) return;
    const res = await api('POST', `/work-orders/${id}/assign`, { assigned_to: person });
    if (res.code === 0) loadWorkOrders();
    else alert(res.message);
}

async function startOrder(id) {
    const res = await api('POST', `/work-orders/${id}/start`);
    if (res.code === 0) loadWorkOrders();
    else alert(res.message);
}

async function completeOrder(id) {
    const resolution = prompt('请输入处理结果:');
    if (!resolution) return;
    const duration = prompt('实际耗时(分钟):', '60');
    const res = await api('POST', `/work-orders/${id}/complete`, {
        resolution,
        actual_duration: parseInt(duration) || 0,
    });
    if (res.code === 0) loadWorkOrders();
    else alert(res.message);
}

async function closeOrder(id) {
    if (!confirm('确定关闭此工单？')) return;
    const res = await api('POST', `/work-orders/${id}/close`);
    if (res.code === 0) loadWorkOrders();
    else alert(res.message);
}

async function viewOrder(id) {
    const res = await api('GET', `/work-orders/${id}`);
    if (res.code !== 0) return;
    const w = res.data;
    const statusInfo = WO_STATUS_MAP[w.status] || { label: w.status, class: '' };
    const typeInfo = WO_TYPE_MAP[w.order_type] || { label: w.order_type, class: '' };

    let faultPhotosHtml = '';
    if (w.fault_photos && w.fault_photos.length > 0) {
        faultPhotosHtml = '<div class="photo-gallery" style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px;">' +
            w.fault_photos.map(p => `<img src="${p}" style="width:80px;height:80px;object-fit:cover;border-radius:4px;cursor:pointer;" onclick="window.open('${p}')">`).join('') +
            '</div>';
    }

    let resPhotosHtml = '';
    if (w.resolution_photos && w.resolution_photos.length > 0) {
        resPhotosHtml = '<div class="photo-gallery" style="display:flex;gap:8px;flex-wrap:wrap;margin-top:8px;">' +
            w.resolution_photos.map(p => `<img src="${p}" style="width:80px;height:80px;object-fit:cover;border-radius:4px;cursor:pointer;" onclick="window.open('${p}')">`).join('') +
            '</div>';
    }

    const html = `
        <div class="form-group"><label>工单号</label><input value="${w.order_no}" disabled></div>
        <div class="form-group"><label>设备</label><input value="${w.equipment?.name || w.equipment_id}" disabled></div>
        <div class="form-group"><label>类型</label><input value="${typeInfo.label}" disabled></div>
        <div class="form-group"><label>状态</label><input value="${statusInfo.label}" disabled></div>
        <div class="form-group"><label>优先级</label><input value="${PRIORITY_MAP[w.priority]?.label || w.priority}" disabled></div>
        <div class="form-group"><label>故障描述</label><textarea disabled>${w.fault_description || '-'}</textarea>${faultPhotosHtml}</div>
        <div class="form-group"><label>报修人</label><input value="${w.reporter_name || '-'}" disabled></div>
        <div class="form-group"><label>维修人</label><input value="${w.assigned_to || '-'}" disabled></div>
        <div class="form-group"><label>处理结果</label><textarea disabled>${w.resolution || '-'}</textarea>${resPhotosHtml}</div>
        <div class="form-group"><label>实际耗时</label><input value="${w.actual_duration ? w.actual_duration + '分钟' : '-'}" disabled></div>
        <div class="form-group"><label>停机时长</label><input value="${w.downtime_hours ? w.downtime_hours + '小时' : '-'}" disabled></div>
        <div class="form-group"><label>创建时间</label><input value="${formatDate(w.created_at)}" disabled></div>
        <div class="form-actions"><button class="btn btn-secondary" onclick="closeModal()">关闭</button></div>
    `;
    openModal('工单详情 - ' + w.order_no, html);
}

// Spare Parts
async function loadSpareParts() {
    const res = await api('GET', '/equipment?page=1&page_size=100');
    if (res.code !== 0) return;

    const equipmentList = res.data;
    let allParts = [];
    for (const eq of equipmentList) {
        const partsRes = await api('GET', `/equipment/${eq.id}/spare-parts`);
        if (partsRes.code === 0 && partsRes.data) {
            partsRes.data.forEach(p => { p._equipment_name = eq.name; });
            allParts = allParts.concat(partsRes.data);
        }
    }

    const search = document.getElementById('sp-search')?.value?.toLowerCase() || '';
    if (search) {
        allParts = allParts.filter(p =>
            p.part_code.toLowerCase().includes(search) ||
            p.part_name.toLowerCase().includes(search)
        );
    }

    const tbody = document.querySelector('#spareparts-table tbody');
    tbody.innerHTML = allParts.map(p => `
        <tr>
            <td>${p.part_code}</td>
            <td>${p.part_name}</td>
            <td>${p.specification || '-'}</td>
            <td>${p._equipment_name || '-'}</td>
            <td>${p.quantity < p.min_quantity ? `<span style="color:var(--danger);font-weight:600">${p.quantity}</span>` : p.quantity}</td>
            <td>${p.min_quantity}</td>
            <td>${p.unit_price ? p.unit_price.toFixed(2) : '-'}</td>
            <td>${p.supplier || '-'}</td>
            <td class="actions-cell">
                <button class="btn btn-sm btn-primary" onclick="editSparePart(${p.id})">编辑</button>
                <button class="btn btn-sm btn-danger" onclick="deleteSparePart(${p.id})">删除</button>
            </td>
        </tr>
    `).join('');
}

document.getElementById('sp-search')?.addEventListener('input', loadSpareParts);

function showSparePartForm() {
    const html = `
        <div class="form-group"><label>所属设备ID</label><input id="f-speid" type="number"></div>
        <div class="form-group"><label>备件编号</label><input id="f-spcode"></div>
        <div class="form-group"><label>备件名称</label><input id="f-spname"></div>
        <div class="form-group"><label>规格型号</label><input id="f-spspec"></div>
        <div class="form-group"><label>库存数量</label><input id="f-spqty" type="number" value="0"></div>
        <div class="form-group"><label>最低库存</label><input id="f-spmin" type="number" value="1"></div>
        <div class="form-group"><label>单价(元)</label><input id="f-spprice" type="number" step="0.01"></div>
        <div class="form-group"><label>供应商</label><input id="f-spsupplier"></div>
        <div class="form-actions">
            <button class="btn btn-secondary" onclick="closeModal()">取消</button>
            <button class="btn btn-primary" onclick="saveSparePart()">保存</button>
        </div>
    `;
    openModal('新增备件', html);
}

async function saveSparePart() {
    const body = {
        equipment_id: parseInt(document.getElementById('f-speid').value),
        part_code: document.getElementById('f-spcode').value,
        part_name: document.getElementById('f-spname').value,
        specification: document.getElementById('f-spspec').value,
        quantity: parseInt(document.getElementById('f-spqty').value),
        min_quantity: parseInt(document.getElementById('f-spmin').value),
        unit_price: parseFloat(document.getElementById('f-spprice').value) || 0,
        supplier: document.getElementById('f-spsupplier').value,
    };
    const res = await api('POST', '/spare-parts', body);
    if (res.code === 0) { closeModal(); loadSpareParts(); }
    else alert(res.message);
}

async function editSparePart(id) {
    const res = await api('GET', `/spare-parts/${id}`);
    if (res.code !== 0) return;
    const p = res.data;
    const html = `
        <div class="form-group"><label>备件名称</label><input id="f-spname" value="${p.part_name}"></div>
        <div class="form-group"><label>规格型号</label><input id="f-spspec" value="${p.specification || ''}"></div>
        <div class="form-group"><label>库存数量</label><input id="f-spqty" type="number" value="${p.quantity}"></div>
        <div class="form-group"><label>最低库存</label><input id="f-spmin" type="number" value="${p.min_quantity}"></div>
        <div class="form-group"><label>单价(元)</label><input id="f-spprice" type="number" step="0.01" value="${p.unit_price || ''}"></div>
        <div class="form-group"><label>供应商</label><input id="f-spsupplier" value="${p.supplier || ''}"></div>
        <div class="form-actions">
            <button class="btn btn-secondary" onclick="closeModal()">取消</button>
            <button class="btn btn-primary" onclick="updateSparePart(${id})">保存</button>
        </div>
    `;
    openModal('编辑备件', html);
}

async function updateSparePart(id) {
    const body = {
        part_name: document.getElementById('f-spname').value,
        specification: document.getElementById('f-spspec').value,
        quantity: parseInt(document.getElementById('f-spqty').value),
        min_quantity: parseInt(document.getElementById('f-spmin').value),
        unit_price: parseFloat(document.getElementById('f-spprice').value) || 0,
        supplier: document.getElementById('f-spsupplier').value,
    };
    const res = await api('PUT', `/spare-parts/${id}`, body);
    if (res.code === 0) { closeModal(); loadSpareParts(); }
    else alert(res.message);
}

async function deleteSparePart(id) {
    if (!confirm('确定要删除此备件吗？')) return;
    await api('DELETE', `/spare-parts/${id}`);
    loadSpareParts();
}

// Modal
function openModal(title, bodyHtml) {
    document.getElementById('modal-title').textContent = title;
    document.getElementById('modal-body').innerHTML = bodyHtml;
    document.getElementById('modal-overlay').style.display = 'flex';
}

function closeModal() {
    document.getElementById('modal-overlay').style.display = 'none';
}

document.getElementById('modal-overlay').addEventListener('click', (e) => {
    if (e.target === e.currentTarget) closeModal();
});

// Pagination
function renderPagination(containerId, total, page, pageSize, loadFn) {
    const container = document.getElementById(containerId);
    if (!container) return;
    const totalPages = Math.ceil(total / pageSize);
    if (totalPages <= 1) { container.innerHTML = ''; return; }

    let html = '';
    html += `<button ${page <= 1 ? 'disabled' : ''} onclick="(${loadFn.name})(${page - 1})">上一页</button>`;
    const start = Math.max(1, page - 2);
    const end = Math.min(totalPages, page + 2);
    for (let i = start; i <= end; i++) {
        html += `<button class="${i === page ? 'active' : ''}" onclick="(${loadFn.name})(${i})">${i}</button>`;
    }
    html += `<button ${page >= totalPages ? 'disabled' : ''} onclick="(${loadFn.name})(${page + 1})">下一页</button>`;
    container.innerHTML = html;
}

// Init
loadDashboard();
