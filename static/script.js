// Global vars
const canvas = document.getElementById('drawCanvas');
const ctx = canvas.getContext('2d');
let isDrawing = false;
let strokes = [];       
let currentStroke = []; 
let currentVariations = [];
let autoRecognizeEnabled = false;
let confidenceThreshold = 0.5;
let autoRecognizeTimer = null;

// Setup
ctx.lineWidth = 4;
ctx.lineCap = 'round';
ctx.lineJoin = 'round';
ctx.fillStyle = 'white';
ctx.fillRect(0, 0, canvas.width, canvas.height);

// Listeners
canvas.addEventListener('mousedown', startDrawing);
canvas.addEventListener('mousemove', draw);
canvas.addEventListener('mouseup', stopDrawing);
canvas.addEventListener('mouseout', stopDrawing);

// Touch support
canvas.addEventListener('touchstart', (e) => {
    e.preventDefault();
    const touch = e.touches[0];
    const mouseEvent = new MouseEvent('mousedown', {
        clientX: touch.clientX,
        clientY: touch.clientY
    });
    canvas.dispatchEvent(mouseEvent);
});
canvas.addEventListener('touchmove', (e) => {
    e.preventDefault();
    const touch = e.touches[0];
    const mouseEvent = new MouseEvent('mousemove', {
        clientX: touch.clientX,
        clientY: touch.clientY
    });
    canvas.dispatchEvent(mouseEvent);
});
canvas.addEventListener('touchend', () => {
    const mouseEvent = new MouseEvent('mouseup', {});
    canvas.dispatchEvent(mouseEvent);
});

// Load on start
window.onload = () => {
    loadStats();
    loadCategories();
};

function getPos(e) {
    const rect = canvas.getBoundingClientRect();
    return { x: Math.floor(e.clientX - rect.left), y: Math.floor(e.clientY - rect.top) };
}

function startDrawing(e) {
    isDrawing = true;
    const pos = getPos(e);
    currentStroke = [[pos.x, pos.y]];
    ctx.beginPath();
    ctx.moveTo(pos.x, pos.y);
    ctx.strokeStyle = document.getElementById('colorPicker').value;
}

function draw(e) {
    if (!isDrawing) return;
    const pos = getPos(e);
    currentStroke.push([pos.x, pos.y]);
    ctx.lineTo(pos.x, pos.y);
    ctx.stroke();
}

function stopDrawing() {
    if (!isDrawing) return;
    isDrawing = false;
    if (currentStroke.length > 0) {
        strokes.push(currentStroke);
    }
    currentStroke = [];
    
    // Auto recognize if enabled
    if (autoRecognizeEnabled) {
        clearTimeout(autoRecognizeTimer);
        autoRecognizeTimer = setTimeout(() => {
            if (strokes.length > 0) {
                analyzeVector();
            }
        }, 500); // Wait 500ms after drawing stops
    }
}

function redrawAll() {
    ctx.fillStyle = 'white';
    ctx.fillRect(0, 0, canvas.width, canvas.height);
    ctx.strokeStyle = document.getElementById('colorPicker').value;
    strokes.forEach(stroke => {
        if (stroke.length < 1) return;
        ctx.beginPath();
        ctx.moveTo(stroke[0][0], stroke[0][1]);
        for (let i = 1; i < stroke.length; i++) ctx.lineTo(stroke[i][0], stroke[i][1]);
        ctx.stroke();
    });
}

function undoStroke() { 
    if (strokes.length > 0) { 
        strokes.pop(); 
        redrawAll(); 
    } 
}

function clearCanvas() { 
    strokes = []; 
    redrawAll(); 
    document.getElementById('result').innerText = '就绪';
    document.getElementById('topResults').innerHTML = '';
}

// Tab switching
function switchTab(tabName, element) {
    document.querySelectorAll('.tab').forEach(t => t.classList.remove('active'));
    document.querySelectorAll('.tab-content').forEach(c => c.classList.remove('active'));
    
    if (element) {
        element.classList.add('active');
    }
    
    document.getElementById(`tab-${tabName}`).classList.add('active');
    
    if (tabName === 'stats') {
        loadStats();
    } else if (tabName === 'train') {
        loadCategories();
    }
}

// Auto recognize toggle
function toggleAutoRecognize() {
    autoRecognizeEnabled = document.getElementById('autoRecognize').checked;
    if (autoRecognizeEnabled && strokes.length > 0) {
        analyzeVector();
    }
}

// Threshold update
function updateThreshold(value) {
    confidenceThreshold = value / 100;
    document.getElementById('thresholdValue').innerText = value + '%';
}

// --- Inference ---
async function analyzeVector() {
    if (strokes.length === 0) return;
    const payload = { strokes: strokes, color: document.getElementById('colorPicker').value };
    document.getElementById('statusBar').innerText = '正在识别...';
    
    try {
        const response = await fetch('/api/analyze/vector', {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
        });
        const data = await response.json();
        displayResult(data);
    } catch (err) { 
        console.error(err);
        document.getElementById('statusBar').innerText = '识别失败';
    }
}

function displayResult(data) {
    const results = data.results || [];
    const resultEl = document.getElementById('result');
    const topResultsEl = document.getElementById('topResults');
    topResultsEl.innerHTML = '';

    if (results.length === 0) { 
        resultEl.innerText = "无法识别"; 
        document.getElementById('statusBar').innerText = '无法识别';
        return; 
    }

    const top = results[0];
    const percent = (top.score * 100).toFixed(1);
    
    // Apply threshold
    if (top.score < confidenceThreshold) {
        resultEl.innerText = `置信度不足 (${percent}% < ${(confidenceThreshold*100).toFixed(0)}%)`;
        resultEl.style.color = "orange";
    } else {
        resultEl.innerText = `识别结果: ${top.name} (${percent}%)`;
        resultEl.style.color = "white";
    }
    document.getElementById('statusBar').innerText = `识别完成: ${top.name}`;

    results.forEach(item => {
        const p = (item.score * 100).toFixed(1);
        const div = document.createElement('div');
        div.className = 'result-item';
        div.style.padding = "5px 0";
        div.style.borderBottom = "1px solid #333";
        div.style.cursor = "pointer";
        div.style.transition = "background 0.2s";
        div.onmouseenter = () => div.style.background = "#333";
        div.onmouseleave = () => div.style.background = "transparent";
        div.onclick = () => {
            const labelInput = document.getElementById('trainLabel');
            const currentValue = labelInput.value.trim();
            const newName = item.name;
            
            if (currentValue === '') {
                labelInput.value = newName;
            } else {
                const names = currentValue.split(',').map(n => n.trim()).filter(n => n);
                if (!names.includes(newName)) {
                    names.push(newName);
                    labelInput.value = names.join(', ');
                }
            }
            labelInput.focus();
            switchTab('train');
        };
        div.innerHTML = `
            <div style="display:flex; justify-content:space-between; color:#ccc; font-size:12px;">
                <span style="color:#007acc;">${item.name}</span>
                <span>${p}%</span>
            </div>
            <div style="height:4px; background:#333; margin-top:4px; border-radius:2px;">
                <div style="height:100%; background:#007acc; width:${p}%; border-radius:2px;"></div>
            </div>
        `;
        topResultsEl.appendChild(div);
    });
}

// --- Stats ---
async function loadStats() {
    try {
        const response = await fetch('/api/stats');
        const data = await response.json();
        
        document.getElementById('totalTemplates').innerText = data.totalTemplates || 0;
        document.getElementById('totalCategories').innerText = data.totalCategories || 0;
        
        const avg = data.totalCategories > 0 ? (data.totalTemplates / data.totalCategories).toFixed(1) : 0;
        document.getElementById('avgSamples').innerText = avg;
        
        // Category details
        const statsEl = document.getElementById('categoryStats');
        statsEl.innerHTML = '';
        
        if (data.categories && data.categories.length > 0) {
            data.categories.forEach(cat => {
                const div = document.createElement('div');
                div.className = 'category-item';
                div.innerHTML = `
                    <span>${cat.name}</span>
                    <span class="category-count">${cat.count}</span>
                `;
                statsEl.appendChild(div);
            });
        } else {
            statsEl.innerHTML = '<div style="color:#888; font-size:12px; padding:10px;">暂无数据</div>';
        }
    } catch (err) {
        console.error("Failed to load stats", err);
    }
}

function refreshStats() {
    loadStats();
    document.getElementById('statusBar').innerText = '统计已刷新';
}

async function loadCategories() {
    try {
        const response = await fetch('/api/classes');
        const data = await response.json();
        const listEl = document.getElementById('categoryList');
        
        if (data.classes && data.classes.length > 0) {
            listEl.innerHTML = data.classes.map(c => 
                `<div class="category-item">
                    <span>${c}</span>
                    <button class="btn btn-outline btn-small" onclick="switchTab('recognize'); document.getElementById('trainLabel').value='${c}'; analyzeVector();">测试</button>
                </div>`
            ).join('');
        } else {
            listEl.innerHTML = '<div style="color:#888; font-size:12px; padding:10px;">暂无数据</div>';
        }
    } catch (e) {
        console.error("Failed to load categories", e);
    }
}

// --- Augmentation & Training ---
async function openAugmentationModal() {
    const labelInput = document.getElementById('trainLabel').value.trim();
    if (!labelInput || strokes.length === 0) {
        alert("请输入名称并绘制图形。");
        return;
    }
    
    document.getElementById('statusBar').innerText = '正在生成变体...';
    const payload = { strokes: strokes, color: "#000000" };
    
    try {
        const response = await fetch('/api/augment', {
            method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
        });
        const data = await response.json();
        currentVariations = data.variations;
        
        renderAugmentationGrid();
        document.getElementById('augModal').style.display = 'flex';
        document.getElementById('statusBar').innerText = '请选择变体保存';
    } catch (err) { console.error(err); }
}

function renderAugmentationGrid() {
    const grid = document.getElementById('augGrid');
    grid.innerHTML = '';
    
    currentVariations.forEach((varStrokes, index) => {
        const div = document.createElement('div');
        div.className = 'aug-item selected';
        div.dataset.index = index;
        div.onclick = () => {
            div.classList.toggle('selected');
            updateCount();
        };
        
        const cvs = document.createElement('canvas');
        cvs.width = 100; cvs.height = 100;
        renderThumbnail(cvs, varStrokes);
        
        div.appendChild(cvs);
        grid.appendChild(div);
    });
    updateCount();
}

function updateCount() {
    const count = document.querySelectorAll('.aug-item.selected').length;
    document.getElementById('augCount').innerText = count;
}

function closeAugModal() {
    document.getElementById('augModal').style.display = 'none';
}

async function confirmTrain() {
    const labelInput = document.getElementById('trainLabel').value.trim();
    if (!labelInput) {
        alert("请输入名称。");
        return;
    }
    
    const labels = labelInput.split(',').map(l => l.trim()).filter(l => l.length > 0);
    
    const selectedIndices = Array.from(document.querySelectorAll('.aug-item.selected'))
        .map(el => parseInt(el.dataset.index));
    
    const selectedSamples = selectedIndices.map(i => currentVariations[i]);
    
    if (selectedSamples.length === 0) {
        alert("请至少选择一个变体。");
        return;
    }
    
    document.getElementById('statusBar').innerText = `正在保存 ${labels.length} 个类别...`;
    
    let successCount = 0;
    let failCount = 0;
    
    for (const label of labels) {
        try {
            const payload = { label: label, samples: selectedSamples, color: "#000000" };
            const response = await fetch('/api/train/batch', {
                method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(payload)
            });
            const data = await response.json();
            if (data.status === 'success') {
                successCount++;
            } else {
                failCount++;
            }
        } catch (err) {
            console.error(`Failed to train ${label}:`, err);
            failCount++;
        }
    }
    
    if (successCount > 0) {
        document.getElementById('statusBar').innerText = 
            `学习成功! ${successCount} 个类别已保存，每个类别 ${selectedSamples.length} 个样本。`;
        closeAugModal();
        clearCanvas();
        loadStats();
        loadCategories();
    } else {
        document.getElementById('statusBar').innerText = `保存失败，请重试。`;
    }
}

function renderThumbnail(canvas, strokesData) {
    const ctx = canvas.getContext('2d');
    let minX = Infinity, maxX = -Infinity, minY = Infinity, maxY = -Infinity;
    strokesData.forEach(s => s.forEach(p => {
        if(p[0]<minX) minX=p[0]; if(p[0]>maxX) maxX=p[0];
        if(p[1]<minY) minY=p[1]; if(p[1]>maxY) maxY=p[1];
    }));
    
    const w = maxX - minX || 1;
    const h = maxY - minY || 1;
    const scale = Math.min(canvas.width/w, canvas.height/h) * 0.8;
    const dx = (canvas.width - w*scale)/2 - minX*scale;
    const dy = (canvas.height - h*scale)/2 - minY*scale;
    
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.beginPath();
    ctx.strokeStyle = '#333';
    ctx.lineWidth = 2;
    
    strokesData.forEach(stroke => {
        if (stroke.length < 1) return;
        ctx.moveTo(stroke[0][0]*scale + dx, stroke[0][1]*scale + dy);
        for(let i=1; i<stroke.length; i++) 
            ctx.lineTo(stroke[i][0]*scale + dx, stroke[i][1]*scale + dy);
    });
    ctx.stroke();
}
