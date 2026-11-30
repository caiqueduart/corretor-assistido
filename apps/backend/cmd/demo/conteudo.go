package main

// Conteúdo fictício da demonstração. Os textos têm desvios que o motor simulado
// reconhece (ortografia, pontuação e marcas de variação linguística, como "pra"
// e "cê"), para a revisão e as métricas terem o que mostrar.

type alunoDemo struct {
	matricula string
	turma     string
	grupo     string
	nome      string // só para a lista de chamada local (fictício)
}

var alunosDemo = []alunoDemo{
	// 8º A
	{"2026081001", "8º A", "Urbano", "Ana Clara Moreira"},
	{"2026081002", "8º A", "Rural", "Bruno Henrique Lima"},
	{"2026081003", "8º A", "Urbano", "Carolina Duarte"},
	{"2026081004", "8º A", "Migrante de outra região", "Davi Albuquerque"},
	{"2026081005", "8º A", "Urbano", "Eduarda Nogueira"},
	{"2026081006", "8º A", "Rural", "Felipe Aragão"},
	{"2026081007", "8º A", "Não informado", "Gabriela Prates"},
	{"2026081008", "8º A", "Urbano", "Heitor Campos"},
	{"2026081009", "8º A", "Bilíngue / outra língua materna", "Isabela Yamamoto"},
	{"2026081010", "8º A", "Rural", "João Pedro Siqueira"},
	// 8º B
	{"2026082001", "8º B", "Rural", "Kauã Ferreira"},
	{"2026082002", "8º B", "Quilombola", "Larissa Conceição"},
	{"2026082003", "8º B", "Urbano", "Matheus Rocha"},
	{"2026082004", "8º B", "Quilombola", "Nicole Santana"},
	{"2026082005", "8º B", "Rural", "Otávio Brandão"},
	{"2026082006", "8º B", "Urbano", "Pietra Monteiro"},
	{"2026082007", "8º B", "Migrante de outra região", "Rafael Ventura"},
	{"2026082008", "8º B", "Rural", "Sofia Bezerra"},
	{"2026082009", "8º B", "Não informado", "Thiago Peixoto"},
	{"2026082010", "8º B", "Quilombola", "Valentina Assis"},
	// 9º A
	{"2026091001", "9º A", "Rural", "Arthur Pimentel"},
	{"2026091002", "9º A", "Urbano", "Beatriz Fontes"},
	{"2026091003", "9º A", "Urbano", "Caio Mendonça"},
	{"2026091004", "9º A", "Rural", "Daniela Freitas"},
	{"2026091005", "9º A", "Migrante de outra região", "Enzo Cardoso"},
	{"2026091006", "9º A", "Urbano", "Fernanda Lacerda"},
	{"2026091007", "9º A", "Bilíngue / outra língua materna", "Gustavo Okada"},
	{"2026091008", "9º A", "Rural", "Helena Vasconcelos"},
	{"2026091009", "9º A", "Urbano", "Igor Tavares"},
	{"2026091010", "9º A", "Quilombola", "Júlia Nascimento"},
}

type propostaDemo struct {
	tema      string
	genero    string
	enunciado string
	turmas    []string
	prazoDias int // em relação a hoje
	encerrada bool
	enem      bool // modalidade ENEM; as demais usam a correção convencional
	criadaHa  int  // dias atrás
	frases    []string
}

var propostasDemo = []propostaDemo{
	{
		tema:      "Os desafios da mobilidade no campo e na cidade",
		genero:    "Dissertativo-argumentativo",
		enunciado: "Com base nos textos lidos em sala, escreva um texto dissertativo-argumentativo sobre os desafios de se deslocar no campo e na cidade. Apresente ao menos dois argumentos e uma proposta de solução.",
		turmas:    []string{"9º A"},
		prazoDias: 2, criadaHa: 9, enem: true,
		frases: []string{
			"Todo dia eu pego o onibus antes das seis horas pra chegar na escola.",
			"Segundo uma pesquisa feita pela turma, metade dos alunos gasta mais de uma hora no caminho.",
			"Portanto, a prefeitura deve criar linhas escolares por meio de parcerias com as empresas de onibus, a fim de garantir que ninguem perca aula.",
			"Na minha opinião o transporte público precisa melhorar muito.",
			"O caminho é longo e as vezes o onibus nem passa quando chove.",
			"Muita gente ja desistiu de estudar por causa da distância.",
			"A cidade tem mais opções de transporte, mais tem trânsito o dia inteiro.",
			"Tambem faltam ciclovias seguras para quem vai de bicicleta.",
			"Derrepente a estrada fica cheia de lama e ninguem consegue passar.",
			"O governo deveria investir em estradas e em mais horários de onibus.",
			"Cê imagina acordar cinco horas pra estudar e ainda chegar atrasado.",
			"Uma solução seria criar linhas especiais para os estudantes da zona rural.",
			"Dessa forma, a distância deixaria de ser um motivo para tantos jovens abandonarem os estudos no interior.",
			"Porem, é difícil resolver isso sem ouvir quem mora longe da escola.",
			"Alem disso, o preço da passagem pesa no orçamento das familias.",
		},
	},
	{
		tema:      "Uma memória da minha família",
		genero:    "Relato",
		enunciado: "Converse com alguém da sua família e relate uma memória marcante dessa pessoa. Conte onde aconteceu, quem estava lá e por que essa história é importante para vocês.",
		turmas:    []string{"8º A", "8º B"},
		prazoDias: 12, criadaHa: 5,
		frases: []string{
			"Minha avó contou uma historia que eu nunca vou esquecer.",
			"Ela morava num sítio e ia pra escola a pé todo sabado de manhã.",
			"No caminho tinha um rio e as vezes a ponte caía com a chuva.",
			"Ela disse que ja carregou os irmãos nas costas pra atravessar.",
			"Foi um dia inesquecivel quando o pai dela comprou o primeiro rádio.",
			"Todo mundo da familia se juntava pra ouvir as noticias e as músicas.",
			"Tambem tinha festa junina com fogueira, quentão e quadrilha.",
			"Cê acredita que ela aprendeu a ler sozinha com um jornal velho?",
			"Ninguem na casa sabia ler, porem ela não desistiu.",
			"Hoje ela fala que estudar foi a coisa mais dificil e mais bonita da vida dela.",
			"Eu fiquei orgulhoso de ouvir essa historia da minha familia.",
			"Depois da conversa eu entendi por que ela gosta tanto de livros.",
		},
	},
	{
		tema:      "O celular na escola: aliado ou distração?",
		genero:    "Artigo de opinião",
		enunciado: "A escola discute uma regra para o uso do celular em sala. Escreva um artigo de opinião defendendo o seu ponto de vista, com argumentos e exemplos.",
		turmas:    []string{"9º A"},
		prazoDias: -3, criadaHa: 16,
		frases: []string{
			"Na minha opinião o celular pode ajudar muito nas aulas.",
			"Ele é rapido para pesquisar uma palavra ou uma noticia.",
			"Mais tem gente que fica só nas redes sociais e não presta atenção.",
			"O ultimo trabalho de matematica eu fiz com um aplicativo de gráficos.",
			"Tambem dá pra gravar a explicação e estudar depois em casa.",
			"Porem, a escola precisa combinar regras claras com os alunos.",
			"Alguem sempre vai usar o celular errado, com ou sem proibição.",
			"Proibir tudo é mais dificil do que ensinar a usar direito.",
			"Cê já viu como a turma fica animada quando a aula usa tecnologia?",
			"Alem de pesquisar, dá pra treinar portugues com jogos de palavras.",
			"Por isso eu defendo o uso do celular com combinados na escola mas com limites.",
			"O importante é que o celular seja uma ferramenta e não uma distração.",
		},
	},
	{
		tema:      "Carta ao prefeito sobre o nosso bairro",
		genero:    "Carta argumentativa",
		enunciado: "Escreva uma carta ao prefeito apresentando um problema do seu bairro e propondo uma solução. Use argumentos e seja respeitoso.",
		turmas:    []string{"8º A", "8º B"},
		prazoDias: -20, encerrada: true, criadaHa: 26,
		frases: []string{
			"Senhor prefeito, escrevo pra falar sobre a praça do meu bairro.",
			"A praça ja foi um lugar bonito, mais tem lixo em todo canto agora.",
			"As crianças não têm onde brincar e as familias ficam em casa.",
			"Tambem falta iluminação e ninguem se sente seguro à noite.",
			"Derrepente uma lâmpada queima e demora meses pra trocar.",
			"Na minha opinião o bairro merece mais atenção da prefeitura.",
			"Peço que a praça seja limpa todo sabado e que coloquem mais lixeiras.",
			"Alem disso, seria bom ter uma quadra pra jogar bola.",
			"Cê pode contar com os moradores pra cuidar do espaço.",
			"Porem, sem a ajuda da prefeitura é muito dificil mudar.",
			"Agradeço a atenção e espero uma resposta rapido.",
			"Atenciosamente, um morador que gosta muito do bairro.",
		},
	},
	{
		tema:      "A festa da minha comunidade",
		genero:    "Narrativo",
		enunciado: "Narre uma festa ou celebração da sua comunidade, com personagens, lugar e um acontecimento inesperado.",
		turmas:    []string{"8º B"},
		prazoDias: 20, criadaHa: 1,
	},
	{
		tema:      "Caminhos para combater a desinformação entre os jovens",
		genero:    "Dissertativo-argumentativo",
		enunciado: "A partir dos textos motivadores, redija um texto dissertativo-argumentativo sobre os caminhos para combater a desinformação entre os jovens. Defenda um ponto de vista e elabore uma proposta de intervenção que respeite os direitos humanos.",
		turmas:    []string{"9º A"},
		prazoDias: -24, encerrada: true, enem: true, criadaHa: 34,
		frases: []string{
			"Nos dias de hoje, a desinformação se espalha muito rapido pelas redes sociais.",
			"Segundo pesquisas recentes, a maioria dos jovens ja compartilhou uma noticia falsa sem perceber.",
			"Isso acontece porque as mensagens chegam pelo celular e parecem confiáveis.",
			"Além disso, muitas familias não conversam sobre o que leem na internet.",
			"Por exemplo, na pandemia circularam receitas falsas que colocaram vidas em risco.",
			"No entanto, a escola pode ensinar a checar a fonte antes de acreditar em algo.",
			"Cê sabe quem escreveu a mensagem que chegou no grupo da familia?",
			"Dessa forma, o jovem aprende a desconfiar de títulos exagerados.",
			"Mais nem sempre há tempo nas aulas pra falar sobre isso.",
			"Portanto, o Ministério da Educação deve incluir a educação midiática no currículo por meio de oficinas semanais, a fim de formar leitores críticos.",
			"A mídia também precisa divulgar campanhas de checagem para que a população reconheça boatos.",
			"Em suma, combater a desinformação é responsabilidade de toda a sociedade.",
			"Segundo especialistas, quem aprende a checar fontes na escola compartilha menos boatos na vida adulta.",
			"Além disso, os aplicativos de mensagem facilitam que uma mentira chegue a milhares de pessoas em poucos minutos.",
			"Por outro lado, muitos jovens já desconfiam de notícias sem autor e procuram confirmar a informação em sites sérios.",
			"Portanto, as famílias também devem conversar sobre o que circula nos grupos, para que ninguem caia em golpes.",
		},
	},
}

// Redações avulsas (sem proposta).
var frasesAvulsas = []string{
	"No fim de semana as minhas primas vieram de longe pra visitar a gente.",
	"Fomos ao rio e ja na chegada começou a chover forte.",
	"Tambem levamos bolo de milho e suco de caju.",
	"Derrepente apareceu um barco com pescadores cantando.",
	"Foi um dia inesquecivel pra toda a familia.",
	"Na minha opinião o melhor foi o almoço debaixo da mangueira.",
	"Porem, a volta de onibus foi demorada e cansativa.",
	"Cê não imagina o tanto de peixe que eles pescaram.",
}

var comentariosProfessor = []string{
	"Muito bem! Suas ideias estão claras. Revise os acentos indicados na reescrita.",
	"Ótimo relato, com detalhes que prendem a leitura. Atenção à pontuação.",
	"Bons argumentos! Na reescrita, cuide dos acentos e da vírgula antes de “mas”.",
	"Gostei muito da sua proposta de solução. Continue assim!",
	"Seu texto está bem organizado. Revise as palavras marcadas.",
	"Texto envolvente! As marcas da fala combinam com o relato; mantenha onde fizer sentido.",
}
