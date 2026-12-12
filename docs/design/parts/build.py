import io, sys
src = io.open(sys.argv[1], encoding='utf-8').read().split('\n')
out_path = sys.argv[2]
head = src[:41]            # linhas 1-41: cabeçalho + CSS base + CSS da Entrada
entrada = src[132:1417]    # linhas 133-1417: tela Entrada intacta
assert entrada[0].startswith('<section class="screen" id="tela-entrada"'), entrada[0]
assert entrada[-1].strip() == '</section>', entrada[-1]
css = io.open('parts/app.css', encoding='utf-8').read()
screens = io.open('parts/screens.html', encoding='utf-8').read()
js = io.open('parts/app.js', encoding='utf-8').read() + io.open('parts/motion.js', encoding='utf-8').read()
css += io.open('parts/motion.css', encoding='utf-8').read() + io.open('parts/logo.css', encoding='utf-8').read()
logo_sym = io.open('parts/logo-symbol.html', encoding='utf-8').read()
NAME = "Internal's Job Site"
VB = 'viewBox="-220 -220 18042 9340"'
LOGO = '<svg class="logo" %s aria-hidden="true"><use href="#logo"/></svg>' % VB
LOGO_XL = '<svg class="logo logo-xl" %s role="img" aria-label="%s"><use href="#logo"/></svg>' % (VB, NAME)
def brand(href, cls='brand-logo'):
    return '<a class="%s" href="%s" aria-label="%s">%s</a>' % (cls, href, NAME, LOGO)
flag = ("<script>(function(){var d=document.documentElement;if(matchMedia('(prefers-reduced-motion: no-preference)').matches){"
        "d.setAttribute('data-motion','');if(window.CSS&&CSS.supports('animation-timeline: view()'))d.setAttribute('data-live','');}})();</script>\n")
def sub(text, old, new, n=1):
    assert text.count(old) == n, (text.count(old), old[:60])
    return text.replace(old, new)
e = '\n'.join(entrada)
e = sub(e, '<h1 class="disp heat" style="font-size: clamp(56px, 12.5vw, 184px);">Enxergue quem já está aqui</h1>',
        '<div class="hero-t"><div class="hero-x"><h1 class="disp heat" style="font-size: clamp(56px, 12.5vw, 184px);">Enxergue quem já está aqui</h1></div></div>')
e = sub(e, '<div aria-hidden="true" style="position: absolute; inset: 0px;">', '<div class="dots" aria-hidden="true" style="position: absolute; inset: 0px;">')
e = sub(e, '<p style="flex: 999 1 420px; max-width: 520px;', '<p data-m style="flex: 999 1 420px; max-width: 520px;')
e = sub(e, '<form class="panel" style="flex: 1 1 340px;', '<form class="panel" data-m style="--i:2;flex: 1 1 340px;')
e = sub(e, '<h2 class="disp" style="font-size: clamp(40px, 6.6vw, 96px); max-width: 1000px;">Um feedback', '<h2 class="disp" data-m style="font-size: clamp(40px, 6.6vw, 96px); max-width: 1000px;">Um feedback')
e = sub(e, '<div style="display: grid; grid-template-columns: repeat(auto-fit, minmax(112px, 1fr)); gap: 16px;">', '<div class="rings" style="display: grid; grid-template-columns: repeat(auto-fit, minmax(112px, 1fr)); gap: 16px;">')
e = sub(e, '<h2 class="disp" style="flex: 1 1 420px; font-size: clamp(44px, 7vw, 96px);">', '<h2 class="disp sweep" style="flex: 1 1 420px; font-size: clamp(44px, 7vw, 96px);">', 4)
e = sub(e, '<footer class="slide" style="background: var(--night); padding-bottom: 32px;">',
        '<footer class="slide" style="background: var(--night); padding-bottom: 32px;">\n    <div class="ft-rings" aria-hidden="true"><span style="--i:0"></span><span style="--i:1"></span><span style="--i:2"></span><span style="--i:3"></span></div>')
e = sub(e, '<a href="#entrada" style="font-size: 16px; font-weight: 600; letter-spacing: -0.02em; text-transform: uppercase; text-decoration: none;">%s</a>' % NAME, brand('#entrada'))
e = sub(e, '<div class="disp heat" aria-hidden="true" style="font-size: 8.2vw; white-space: nowrap;">%s</div>' % NAME, LOGO_XL)
screens = sub(screens, '<a class="brand" href="#meu-espaco">%s</a>' % NAME, brand('#meu-espaco', 'brand brand-logo'))
entrada = e.split('\n')
for nm in ['Ana Ribeiro','Felipe Nunes','Helena Prado']:
    screens = sub(screens, '<span class="nm">%s</span>' % nm, '<span class="nm sweep">%s</span>' % nm)
menu = [('painel','Painel'),('colaboradores','Colaboradores'),('organizacao','Organização'),('perfil','Perfil')]
def nav(active):
    links = ''.join('<a href="#%s"%s>%s</a>' % (k, ' aria-current="page"' if k == active else '', t) for k, t in menu)
    return ('<header class="top">\n  ' + brand('#painel', 'brand brand-logo') + '\n'
            '  <nav class="menu" aria-label="Principal">%s</nav>\n'
            '  <div class="me"><a class="btn sm" href="#feedback">Novo feedback</a>'
            '<span class="av sm" title="Marina Lopes · RH" aria-label="Marina Lopes, administradora">ML</span></div>\n</header>') % links
for k in ['painel','colaboradores','perfil','organizacao','']:
    screens = screens.replace('{{NAV:%s}}' % k, nav(k))
assert '{{NAV' not in screens
tabs = [('entrada','Entrada'),('painel','Painel'),('colaboradores','Colaboradores'),('perfil','Perfil'),
        ('feedback','Registrar feedback'),('promocao','Promoção'),('organizacao','Organização'),
        ('meu-espaco','Meu espaço'),('estados','Estados')]
switcher = ('<div class="switcher">\n  <span class="lbl2">Layout · Observatório v4</span>\n  <nav aria-label="Telas">'
            + ''.join('<a class="tab" href="#%s" data-for="%s">%s</a>' % (k, k, t) for k, t in tabs)
            + '</nav>\n</div>')
doc = '\n'.join(head) + '\n' + css + '</style>\n' + flag + logo_sym + switcher + '\n' + '\n'.join(entrada) + '\n' + screens + js + '\n</body></html>\n'
io.open(out_path, 'w', encoding='utf-8', newline='\n').write(doc)
print(len(doc))
