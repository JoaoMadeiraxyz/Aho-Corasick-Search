package main

import (
	"fmt"
	"strings"
)

type Node struct {
	children map[rune]*Node
	fail     *Node
	output   []string
}

type Root struct {
	root *Node
}

func NewRoot() *Root {
	return &Root{root: &Node{children: make(map[rune]*Node)}}
}

func (b *Root) Add(pattern string) {
	pattern = strings.ToLower(pattern)
	node := b.root
	for _, char := range pattern {
		if node.children[char] == nil {
			node.children[char] = &Node{children: make(map[rune]*Node)}
		}
		node = node.children[char]
	}
	node.output = append(node.output, pattern)
}

func (b *Root) Build() {
	queue := []*Node{}
	for _, node := range b.root.children {
		node.fail = b.root
		queue = append(queue, node)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]

		for char, child := range current.children {
			fail := current.fail
			for fail != nil && fail.children[char] == nil {
				fail = fail.fail
			}
			if fail != nil {
				child.fail = fail.children[char]
			} else {
				child.fail = b.root
			}
			child.output = append(child.output, child.fail.output...)
			queue = append(queue, child)
		}
	}
}

func (b *Root) Search(text string) map[string]int {
	text = strings.ToLower(text)
	node := b.root
	results := make(map[string]int)

	for _, char := range text {
		for node != b.root && node.children[char] == nil {
			node = node.fail
		}
		if node.children[char] != nil {
			node = node.children[char]
		}
		for _, word := range node.output {
			results[word]++
		}
	}

	return results
}

func generateTexto200Linhas() string {
	return `Ele gosta de torta de maçã com canela.
O código dele estava quebrado novamente.
Nele, havia um sentimento estranho.
A maçã caiu no chão e ele ficou triste.
Torta de maçã é a sobremesa preferida dele.
O código estava comentado, mas ninguém entendia.
Ele decidiu reescrever tudo do zero.
Dele veio a ideia de usar interfaces.
Nele, o erro persistia sem explicação.
Comi uma torta ontem e lembrei dele.
A maçã estava podre, mas ele não percebeu.
Código limpo é uma arte que ele dominava.
Nele residia uma confiança inabalável.
Dele só saíam boas soluções.
A torta estava quente, perfeita para o inverno.
Ele testou cada parte do código manualmente.
No chão, uma maçã esquecida apodrecia.
Código duplicado é o pesadelo dele.
Ele esqueceu de salvar antes de fechar.
Dele era a responsabilidade do projeto.
A torta não tinha açúcar, ele reclamou.
Uma maçã por dia mantém o médico longe, dizia ele.
O código não compilava e ninguém sabia por quê.
Nele faltava apenas um ponto e vírgula.
Dele não esperávamos tamanha eficiência.
Ele pediu outra fatia de torta.
A maçã foi colhida pela manhã.
Código bem escrito é prazeroso de ler.
Ele apagou tudo e começou de novo.
Dele partiu a sugestão de usar Go.
A torta esfriou, mas continuava boa.
Nele estavam todos os dados perdidos.
Ele falou sobre código como se fosse poesia.
A maçã estava verde demais para comer.
Código mal indentado irritava ele profundamente.
Dele vinham as soluções mais criativas.
A torta tinha um toque de limão.
Nele havia algo diferente hoje.
Ele compartilhou o código com orgulho.
A maçã foi a última do cesto.
O código gerou erros estranhos em produção.
Ele pensava em refatorar o módulo inteiro.
Dele dependia o sucesso da entrega.
Nele surgiu um novo bug inesperado.
Torta simples é sempre uma boa escolha, dizia ele.
A maçã caiu do prato.
Ele passou horas olhando pro código.
Código assíncrono era novidade pra ele.
Dele vieram várias ideias de otimização.
Nele ninguém confiava no começo.
A torta estava fria, mas ele comeu mesmo assim.
Maçã caramelizada combina com café.
Ele não entendia o porquê do erro.
Código quebrado e deadline próximo.
Dele veio a sugestão salvadora.
Nele se encontrava a última esperança do time.
Ele digitava rápido demais e esquecia os pontos.
A torta ficou pronta em 40 minutos.
Maçã com canela e noz-moscada.
O código finalmente passou nos testes.
Ele merecia uma torta inteira só pra ele.
Dele era o crédito pela correção.
Nele faltava apenas o ajuste final.
Ele mostrou a todos sua nova função.
A maçã que ele trouxe era vermelha.
Código limpo, legível e eficiente.
Torta no forno enquanto ele programava.
Dele partiu o commit final.
Nele tudo se encaixou no final.
Ele suspirou ao ver o bug corrigido.
Maçã orgânica direto da feira.
O código antigo era uma bagunça.
Ele preferia reescrever do que refatorar.
Dele ninguém duvidava mais.
A torta não era boa como antes.
Nele ficou clara a evolução.
Código versionado e testado.
Ele usou slices ao invés de arrays.
Maçã do tipo Fuji, crocante.
Torta rústica, do jeito que ele gostava.
Dele saiu a branch mais limpa do repositório.
Nele os logs estavam claros e precisos.
Ele usava dark mode no editor.
Código modular é mais fácil de manter.
Maçã dourada reluzia na mesa.
Torta doce no café da tarde.
Dele veio a PR com todos os testes.
Nele o sistema começou a rodar liso.
Ele adicionou comentários úteis.
Código documentado com carinho.
Maçã como lanche da tarde.
Torta de maçã clássica, receita da avó dele.
Nele foi encontrado o último erro.
Ele estava cansado, mas satisfeito.
Código refatorado sem quebrar nada.
Dele foi a última palavra na review.
Maçã, torta e café: combo perfeito.
Ele olhou o código e sorriu.
Nele estavam todos os endpoints finais.
Torta quentinha em cima da mesa.
Dele saíram várias libs úteis.
Código lido com atenção revela muito.
Ele gosta de snack enquanto programa.
Maçã é sua fruta preferida.
Torta experimental com maçã verde.
Dele era a única cópia do script.
Nele estavam os dados corrompidos.
Ele encontrou o bug escondido.
Código bem pensado evita retrabalho.
Maçã no bolso da jaqueta dele.
Torta caseira da padaria do bairro.
Nele havia duplicidade de funções.
Ele reorganizou os imports.
Dele partiu a sugestão de migrar tudo.
Código sob controle de versão.
Maçã no café da manhã é rotina.
Torta servida com sorvete.
Ele escreveu testes automatizados.
Dele veio a ideia do retry automático.
Nele nasceu a solução definitiva.
Código com boas práticas é arte.
Ele sabia exatamente o que fazer.
Maçã cortada em fatias perfeitas.
Torta doce demais, mesmo pra ele.
Dele saíram scripts de migração.
Nele estava o token perdido.
Ele deixou comentários sarcásticos no código.
Código legado, mas funcional.
Maçã esquecida em cima da mesa.
Torta feita com carinho.
Dele se esperava perfeição.
Nele rodava o serviço principal.
Ele usava dois monitores.
Código limpo é como poesia técnica.
Maçã descascada na hora.
Torta da noite passada ainda estava boa.
Dele veio o elogio do tech lead.
Nele ocorreu o primeiro deploy.
Ele corrigiu o typo na variável.
Código em português e inglês misturado.
Maçã, banana e torta: sobremesa completa.
Torta com cobertura crocante.
Dele não se esperava menos.
Nele morava o erro que ninguém viu.
Ele precisava de mais café.
Código isolado em microserviços.
Maçã feita no vapor.
Torta servida com creme.
Dele surgiram as melhores documentações.
Nele estavam os exemplos de uso.
Ele atualizou as dependências.
Código bonito é gostoso de ler.
Maçã verde em compota.
Torta salgada também é boa.
Dele era a última tarefa.
Nele ninguém mexia mais.
Ele gostava de estruturar pastas.
Código sem linter é o caos.
Maçã importada da serra.
Torta recheada de memórias.
Dele se originou o novo módulo.
Nele havia linhas mortas.
Ele fez o merge com calma.
Código versionado corretamente.
Maçã já estava no fim da safra.
Torta finalizada com açúcar mascavo.
Dele o time tirou grandes aprendizados.
Nele havia valor demais pra ser descartado.
Ele terminou antes do prazo.
Código final aprovado sem ajustes.
Maçã ou pera? Ele preferia maçã.
Torta servida no fim do expediente.
Dele veio a motivação.
Nele começou a transformação.
Ele finalizou a feature.
Código validado pelo QA.
Maçã gelada no verão.
Torta com gosto de infância.
Dele partiu o último push.
Nele reinava o silêncio da madrugada.
Ele desligou o computador.`
}

func main() {
	root := NewRoot()
	palavras := []string{"maçã", "código", "torta", "ele", "dele", "nele"}
	for _, palavra := range palavras {
		root.Add(palavra)
	}
	root.Build()

	texto := generateTexto200Linhas()
	resultados := root.Search(texto)

	fmt.Println("Palavras encontradas:")
	for palavra, count := range resultados {
		fmt.Printf("%s: %d vez(es)\n", palavra, count)
	}
}
