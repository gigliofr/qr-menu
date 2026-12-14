// Effetto parallasse leggero sui movimenti del mouse
document.addEventListener('mousemove', function(e) {
    const container = document.querySelector('.error-container');
    const x = (e.clientX / window.innerWidth) * 10;
    const y = (e.clientY / window.innerHeight) * 10;
    container.style.transform = `translate(${x}px, ${y}px)`;
});

// Log per debugging
console.log('404 Page loaded at:', new Date().toLocaleString('it-IT'));
