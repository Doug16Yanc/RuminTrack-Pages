const btn = document.querySelector('.menu-btn');
const nav = document.getElementById('menu-principal');

if (btn && nav) {
    const definir = (aberto) => {
        nav.classList.toggle('aberto', aberto);
        btn.setAttribute('aria-expanded', aberto);
        btn.setAttribute('aria-label', aberto ? 'Fechar menu' : 'Abrir menu');
    };
    btn.addEventListener('click', () => definir(btn.getAttribute('aria-expanded') !== 'true'));
    nav.addEventListener('click', (e) => { if (e.target.closest('a')) definir(false); });
    document.addEventListener('keydown', (e) => { if (e.key === 'Escape') definir(false); });
}