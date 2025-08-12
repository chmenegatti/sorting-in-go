# Sorting Algorithms in Go

Este repositório apresenta implementações de diversos algoritmos de ordenação em Go, além de benchmarks comparativos entre eles.

## Algoritmos implementados

- **GoSort**: Utiliza a função padrão de ordenação da biblioteca Go (`sort.Sort`).
  - **Prós:** Muito otimizada, fácil de usar, adequada para a maioria dos casos.
  - **Contras:** Não permite customização do algoritmo interno, pode não ser ideal para casos muito específicos.

- **QuickSort**: Algoritmo eficiente de ordenação rápida, baseado em divisão e conquista.
  - **Prós:** Muito rápido na prática, baixo uso de memória, excelente para grandes volumes.
  - **Contras:** Não é estável, desempenho pode degradar em casos já ordenados ou com muitos elementos iguais.

- **HeapSort**: Utiliza uma estrutura de heap para ordenar os elementos.
  - **Prós:** Garantia de tempo O(n log n), não depende de casos específicos, não usa memória extra.
  - **Contras:** Não é estável, geralmente mais lento que QuickSort na prática.

- **RadixSort**: Algoritmo não-comparativo, eficiente para inteiros, ordena por dígitos.
  - **Prós:** Muito rápido para inteiros, tempo linear em muitos casos.
  - **Contras:** Usa mais memória, limitado a tipos de dados específicos (ex: inteiros).

- **MergeSort**: Algoritmo de ordenação por mistura, eficiente e estável, baseado em divisão e conquista.
  - **Prós:** Estável, tempo garantido O(n log n), bom para dados grandes e externos.
  - **Contras:** Usa memória extra proporcional ao tamanho dos dados.

- **SelectionSort**: Algoritmo simples, seleciona repetidamente o menor elemento e coloca na posição correta.
  - **Prós:** Fácil de implementar, não usa memória extra.
  - **Contras:** Muito lento para grandes volumes (O(n²)), não é estável.

- **BubbleSort**: Algoritmo simples, compara e troca elementos adjacentes, repetidamente.
  - **Prós:** Extremamente simples, fácil de entender.
  - **Contras:** Muito lento para grandes volumes (O(n²)), não é usado em aplicações reais.

## Como usar o repositório

1. **Instale as dependências**:

   ```bash
   go get gonum.org/v1/plot/...
   ```

2. **Execute os benchmarks**:

   ```bash
   go test -bench=. -benchmem
   ```

   Isso irá rodar os benchmarks definidos em `sorting_benchmark_test.go` e mostrar os tempos e uso de memória de cada algoritmo.

3. **Gerar o gráfico comparativo**:

   ```bash
   go run benchmark_plot.go
   ```

   O gráfico será salvo como `benchmark_sorting.png` na raiz do projeto.

## Exemplo de gráfico gerado

![Benchmark dos Algoritmos de Ordenação](benchmark_sorting.png)

## Contribuição

Sinta-se à vontade para abrir issues ou pull requests para melhorias ou novas implementações!
