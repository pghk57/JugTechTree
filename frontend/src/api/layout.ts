import dagre from '@dagrejs/dagre'
import type { Edge, Node } from '@xyflow/vue'

const NODE_WIDTH = 120
const NODE_HEIGHT = 80

export function getLayoutedElements(nodes: Node[], edges: Edge[]) {
  const g = new dagre.graphlib.Graph()

  // デフォルトのエッジのラベルにダミーデータとして空のオブジェクトを設定
  g.setDefaultEdgeLabel(() => ({}))

  // グラフのレイアウト方向はrankdirの値で決定されます。'LR'だとノードが左から右に並びます
  g.setGraph({ rankdir: 'BT', ranksep: 80 })

  // ノードのIDとそのサイズ（幅と高さ）を指定して登録します
  nodes.forEach((node) => {
    g.setNode(node.id, { width: NODE_WIDTH, height: NODE_HEIGHT })
  })

  // VueFlowで利用するエッジ情報から、source（ノードの接続元）とtarget（ノードの接続先）をそのまま登録します
  edges.forEach((edge) => {
    g.setEdge(edge.source, edge.target)
  })

  // レイアウトを実行
  dagre.layout(g)

  // レイアウトされたノードの位置情報を元にVueFlow用の位置情報に変換します
  const layoutedNodes = nodes.map((node) => {
    // Dagreから取得したノードの中心位置
    const { x, y } = g.node(node.id)
    return {
      ...node,
      // VueFlowではノードの位置が左上基準なので、中心基準から左上基準に変換
      position: { x: x, y: y },
      style: { width: NODE_WIDTH, height: NODE_HEIGHT },
    }
  })

  return { nodes: layoutedNodes, edges }
}
