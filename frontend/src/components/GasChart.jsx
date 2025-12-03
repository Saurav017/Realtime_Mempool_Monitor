import { Line } from "react-chartjs-2";
import { useRef } from "react";
import {
  Chart as ChartJS,
  LineElement,
  CategoryScale,
  LinearScale,
  PointElement,
} from "chart.js";

ChartJS.register(LineElement, CategoryScale, LinearScale, PointElement);

export default function GasChart({ data }) {
  const chartRef = useRef();

  const chartData = {
    labels: data.map((_, i) => i),
    datasets: [
      {
        label: "Gas Price (Gwei)",
        data: data,
        borderColor: "#00eaff",
        backgroundColor: "rgba(0, 234, 255, 0.2)",
      },
    ],
  };

  return (
    <div className="bg-gray-800 p-4 rounded-lg shadow mb-6">
      <h2 className="text-xl font-bold mb-3">🔥 Live Gas Price</h2>
      <Line ref={chartRef} data={chartData} />
    </div>
  );
}
