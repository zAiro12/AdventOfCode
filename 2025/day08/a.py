# file = open('input.txt')
file = open('prova.txt')
# file = open('2025/day08/prova.txt')

def calcDist(p1: tuple[int, int, int], p2: tuple[int, int, int]) -> float:
    return ((p1[0] - p2[0]) ** 2 + (p1[1] - p2[1]) ** 2 + (p1[2] - p2[2]) ** 2) ** 0.5

def find(x: int) -> int:
    if parent[x] != x:
        parent[x] = find(parent[x])  # path compression
    return parent[x]

def union(x: int, y: int) -> None:
    root_x = find(x)
    root_y = find(y)
    if root_x != root_y:
        parent[root_x] = root_y
        size[root_y] += size[root_x]

point: list[tuple[int, int, int]] = []
edges: list[tuple[float, int, int]] = []
expected = 40

for line in file:
    line = line.strip().split(',')
    point.append((int(line[0]), int(line[1]), int(line[2])))


for i in range(len(point)):
    for j in range(i + 1, len(point)):
        dist = calcDist(point[i], point[j])
        edges.append((dist, i, j))

edges.sort() 

n = len(point)
parent: list[int] = list(range(n))  # ogni nodo è inizialmente il proprio parent
size: list[int] = [1] * n  # ogni gruppo ha dimensione 1

for k in range(min(1000, len(edges))):
    dist, i, j = edges[k]
    union(i, j)

print(size)

result = 0
print(f"Risultato: {result}")
print(expected - result, )