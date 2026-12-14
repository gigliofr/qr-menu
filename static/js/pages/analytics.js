// Dati analytics passati dal server
// (JSON in <script type="application/json" id="analytics-data">)
const analyticsData = JSON.parse(document.getElementById('analytics-data').textContent);
analyticsData.dailyTrend = analyticsData.dailyTrend || [];
analyticsData.deviceStats = analyticsData.deviceStats || {};

// Configurazione comune per tutti i grafici
Chart.defaults.font.family = 'Inter';
Chart.defaults.font.size = 12;
Chart.defaults.color = '#4a5568';

// Trend delle visualizzazioni
const trendCtx = document.getElementById('viewsTrendChart').getContext('2d');
const trendChart = new Chart(trendCtx, {
    type: 'line',
    data: {
        labels: analyticsData.dailyTrend.map(d => {
            const date = new Date(d.date);
            return date.toLocaleDateString('it-IT', { month: 'short', day: 'numeric' });
        }),
        datasets: [{
            label: 'Visualizzazioni',
            data: analyticsData.dailyTrend.map(d => d.views),
            borderColor: '#667eea',
            backgroundColor: 'rgba(102, 126, 234, 0.1)',
            borderWidth: 3,
            fill: true,
            tension: 0.4
        }, {
            label: 'Scansioni QR',
            data: analyticsData.dailyTrend.map(d => d.qr_scans),
            borderColor: '#48bb78',
            backgroundColor: 'rgba(72, 187, 120, 0.1)',
            borderWidth: 3,
            fill: true,
            tension: 0.4
        }]
    },
    options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
            legend: {
                position: 'top'
            }
        },
        scales: {
            y: {
                beginAtZero: true,
                grid: {
                    borderDash: [5, 5]
                }
            },
            x: {
                grid: {
                    display: false
                }
            }
        }
    }
});

// Grafico dispositivi
const devicesCtx = document.getElementById('devicesChart').getContext('2d');
const devicesChart = new Chart(devicesCtx, {
    type: 'doughnut',
    data: {
        labels: Object.keys(analyticsData.deviceStats),
        datasets: [{
            data: Object.values(analyticsData.deviceStats),
            backgroundColor: [
                '#667eea',
                '#764ba2',
                '#f093fb',
                '#f5576c'
            ],
            borderWidth: 0
        }]
    },
    options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
            legend: {
                position: 'bottom'
            }
        }
    }
});

// Grafico orari (se disponibile)
if (analyticsData.hourlyStats && Object.keys(analyticsData.hourlyStats).length > 0) {
    const hourlyCtx = document.getElementById('hourlyChart').getContext('2d');
    const hourlyChart = new Chart(hourlyCtx, {
        type: 'bar',
        data: {
            labels: Object.keys(analyticsData.hourlyStats).map(h => h + ':00'),
            datasets: [{
                label: 'Visite per ora',
                data: Object.values(analyticsData.hourlyStats),
                backgroundColor: 'rgba(102, 126, 234, 0.8)',
                borderRadius: 4
            }]
        },
        options: {
            responsive: true,
            maintainAspectRatio: false,
            plugins: {
                legend: {
                    display: false
                }
            },
            scales: {
                y: {
                    beginAtZero: true
                }
            }
        }
    });
}

// Funzioni interattive
function loadData(days, button) {
    // Aggiorna pulsanti attivi
    document.querySelectorAll('.date-btn').forEach(btn => btn.classList.remove('active'));
    button.classList.add('active');

    // Ricarica dati (implementare chiamata AJAX)
    console.log('Caricamento dati per', days, 'giorni');
    // Qui si farebbe una chiamata fetch() per aggiornare i dati
}

function exportToPDF() {
    // Implementare export PDF
    console.log('Export PDF richiesto');
    alert('Funzione di export PDF in sviluppo');
}

function exportToCSV() {
    // Implementare export CSV
    console.log('Export CSV richiesto');

    // Crea CSV dai dati attuali
    const csvData = [
        ['Data', 'Visualizzazioni', 'Scansioni QR'],
        ...analyticsData.dailyTrend.map(d => [d.date, d.views, d.qr_scans])
    ];

    const csvContent = csvData.map(row => row.join(',')).join('\n');
    const blob = new Blob([csvContent], { type: 'text/csv' });
    const url = window.URL.createObjectURL(blob);

    const a = document.createElement('a');
    a.href = url;
    a.download = 'analytics-' + new Date().toISOString().split('T')[0] + '.csv';
    a.click();

    window.URL.revokeObjectURL(url);
}

// Auto-refresh ogni 5 minuti
setInterval(() => {
    console.log('Auto-refresh dati analytics');
    // Implementare refresh automatico
}, 5 * 60 * 1000);

// Inizializzazione
console.log('Dashboard Analytics caricata');

// Pulsanti della pagina (data-action).
qrActions.loadData = function (el) {
    loadData(parseInt(el.dataset.days, 10), el);
};
qrActions.exportToPDF = function () {
    exportToPDF();
};
qrActions.exportToCSV = function () {
    exportToCSV();
};
