<?php

namespace App\Http\Controllers;

use App\Models\Voltage;
use Illuminate\Http\Request;
use Illuminate\Http\JsonResponse;
use Illuminate\Support\Carbon;
use Illuminate\Support\Facades\Log;
use Illuminate\Support\Facades\DB;

class VoltageController extends Controller
{
    public function store(Request $request): JsonResponse
    {
        try {
            $data = $request->validate([
                'ups_id' => 'required|integer',
                'voltage' => 'required|numeric',
                'timestamp' => 'required|date',
            ]);

            $data['timestamp'] = Carbon::parse($data['timestamp'])->toDateTimeString();

            // Гарантируем использование MySQL и сбрасываем соединение, если было закешировано
            config(['database.default' => 'mysql']);
            DB::purge('mysql');
            DB::reconnect('mysql');

            // Несколько попыток на случай кратковременной недоступности MySQL
            $attempts = 0;
            $lastError = null;
            while ($attempts < 3) {
                try {
                    DB::connection('mysql')->table('voltages')->insert([
                        'ups_id' => (int) $data['ups_id'],
                        'voltage' => (float) $data['voltage'],
                        'timestamp' => $data['timestamp'],
                    ]);
                    $lastError = null;
                    break;
                } catch (\Throwable $e) {
                    $lastError = $e;
                    // Переподключение и небольшая пауза
                    DB::purge('mysql');
                    usleep(150_000);
                    DB::reconnect('mysql');
                }
                $attempts++;
            }

            if ($lastError) {
                throw $lastError;
            }

            return response()->json(['status' => 'ok']);
        } catch (\Throwable $e) {
            Log::error('voltage.store failed', [
                'error' => $e->getMessage(),
                'driver' => DB::connection()->getDriverName(),
                'payload' => $request->all(),
            ]);
            return response()->json(['status' => 'error'], 500);
        }
    }

    public function index(Request $request): JsonResponse
    {
        $limit = (int) ($request->query('limit', 5000));
        if ($limit < 1 || $limit > 50000) {
            $limit = 5000;
        }

        try {
            // Гарантируем подключение именно к MySQL (на случай устаревшего кеша конфигов)
            config(['database.default' => 'mysql']);
            DB::purge('mysql');
            DB::reconnect('mysql');

            $attempts = 0;
            $lastError = null;
            $rows = collect();
            while ($attempts < 3) {
                try {
                    $rows = DB::connection('mysql')
                        ->table('voltages')
                        ->orderBy('timestamp', 'desc')
                        ->limit($limit)
                        ->get();
                    $lastError = null;
                    break;
                } catch (\Throwable $e) {
                    $lastError = $e;
                    DB::purge('mysql');
                    usleep(150_000);
                    DB::reconnect('mysql');
                }
                $attempts++;
            }

            if ($lastError) {
                throw $lastError;
            }

            return response()->json($rows);
        } catch (\Throwable $e) {
            Log::error('voltage.index failed', [
                'error' => $e->getMessage(),
                'driver' => DB::connection()->getDriverName(),
            ]);
            return response()->json(['status' => 'error'], 500);
        }
    }
}


