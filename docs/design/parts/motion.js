<script>
(function(){
  var root=document.documentElement;
  var motion=root.hasAttribute('data-motion'), live=root.hasAttribute('data-live');

  // Altura da barra de telas: menus e blocos fixos ficam logo abaixo dela
  var sw=document.querySelector('.switcher');
  function setSw(){ root.style.setProperty('--sw-h',(sw?sw.offsetHeight:0)+'px'); }
  setSw(); if(window.ResizeObserver&&sw) new ResizeObserver(setSw).observe(sw);

  // Animações presas ao scroll podem ficar com medida antiga depois que o layout muda: realinha
  var q=false;
  function realign(){ if(q||!live||!document.getAnimations) return; q=true; requestAnimationFrame(function(){ q=false;
    document.getAnimations().forEach(function(a){ if(a.timeline&&a.timeline!==document.timeline&&a.playState==='running'){a.pause();a.play();} }); }); }
  if(window.ResizeObserver) new ResizeObserver(realign).observe(document.body);
  if(document.fonts&&document.fonts.ready) document.fonts.ready.then(realign);
  addEventListener('load',realign); addEventListener('hashchange',realign);

  // Numera itens de grupos para a sequência (--i)
  [].forEach.call(document.querySelectorAll('#tela-entrada .rings'),function(g){
    [].forEach.call(g.children,function(c,i){c.style.setProperty('--i',i);});
  });

  // Entradas em cena
  var sel='#tela-entrada [data-m], .app .head, .app .card, .app .filters, .app .bt-stage, .app .zn-map, .app .zn-list>li, .app .rows>.row, .app .step';
  var items=[].slice.call(document.querySelectorAll(sel)).filter(function(el){return !el.closest('[hidden]:not(.screen)');});
  items.forEach(function(el){
    if(!el.hasAttribute('data-m')) el.setAttribute('data-m', el.classList.contains('step')?'side':'');
    var sibs=[].filter.call(el.parentElement.children,function(c){return items.indexOf(c)>=0;});
    el.style.setProperty('--i',Math.min(sibs.indexOf(el),7));
  });
  if(motion&&window.IntersectionObserver){
    var io=new IntersectionObserver(function(es){es.forEach(function(e){
      if(e.isIntersecting) e.target.classList.add('is-in');
      else if(e.target.closest('.screen[hidden]')) e.target.classList.remove('is-in'); // repete ao reabrir a tela
    });},{rootMargin:'0px 0px -6% 0px'});
    items.forEach(function(el){io.observe(el);});
    [].forEach.call(document.querySelectorAll('.ft-rings'),function(el){io.observe(el);});
  } else items.forEach(function(el){el.classList.add('is-in');});

  // Menu interno: recolhe ao descer, volta ao subir
  var lastY=scrollY, run=0, hidden=false;
  function setHidden(v){ hidden=v; [].forEach.call(document.querySelectorAll('.app .top'),function(t){t.classList.toggle('is-hidden',v);}); }
  addEventListener('scroll',function(){
    var y=scrollY, d=y-lastY; lastY=y; if(!d) return;
    if((d>0)!==(run>0)) run=0; run+=d;
    var next=hidden; if(y<80) next=false; else if(run>30) next=true; else if(run<-60) next=false;
    if(next!==hidden) setHidden(next);
  },{passive:true});
  addEventListener('hashchange',function(){ run=0; setHidden(false); });
  document.addEventListener('focusin',function(e){ if(e.target.closest&&e.target.closest('.app .top')) setHidden(false); });

  // Organização: o departamento que cruza o meio da tela acende o círculo dele
  var zl=[].slice.call(document.querySelectorAll('.zn-list>li')), zb=[].slice.call(document.querySelectorAll('.bubbles .bb[data-zn]'));
  if(motion&&window.IntersectionObserver&&zl.length){
    var zio=new IntersectionObserver(function(es){es.forEach(function(e){
      if(!e.isIntersecting) return;
      var k=e.target.getAttribute('data-zn');
      zl.forEach(function(li){li.classList.toggle('is-active',li===e.target);});
      zb.forEach(function(b){b.classList.toggle('is-active',b.getAttribute('data-zn')===k);});
    });},{rootMargin:'-45% 0px -45% 0px'});
    zl.forEach(function(li){zio.observe(li);});
  }

  // Rolagem suave com a roda do mouse, só na Entrada (como no template)
  if(live&&matchMedia('(pointer: fine)').matches){
    var target=scrollY,current=scrollY,last=0,running=false;
    function inner(node,dy){
      for(;node&&node!==document.body&&node!==root;node=node.parentElement){
        if(!/(auto|scroll)/.test(getComputedStyle(node).overflowY)||node.scrollHeight<=node.clientHeight) continue;
        if(dy>0?node.scrollTop+node.clientHeight<node.scrollHeight-1:node.scrollTop>0) return true;
      }
      return false;
    }
    function step(now){
      current+=(target-current)*(1-Math.exp(-5.3*Math.min(.05,(now-last)/1000))); last=now;
      if(Math.abs(target-current)<.5) current=target;
      scrollTo({top:current,behavior:'instant'});
      if(current!==target) requestAnimationFrame(step); else running=false;
    }
    addEventListener('wheel',function(ev){
      var en=document.getElementById('tela-entrada');
      if(!en||en.hidden||ev.ctrlKey||Math.abs(ev.deltaX)>Math.abs(ev.deltaY)||inner(ev.target,ev.deltaY)) return;
      ev.preventDefault();
      if(!running) target=current=scrollY;
      var unit=ev.deltaMode===1?40:ev.deltaMode===2?innerHeight:1;
      target=Math.max(0,Math.min(root.scrollHeight-innerHeight,target+ev.deltaY*unit*.95));
      if(!running){running=true;last=performance.now();requestAnimationFrame(step);}
    },{passive:false});
  }
})();
</script>
