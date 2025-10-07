<?php

use Illuminate\Database\Migrations\Migration;
use Illuminate\Database\Schema\Blueprint;
use Illuminate\Support\Facades\Schema;

return new class extends Migration {
    public function up(): void
    {
        Schema::create('voltages', function (Blueprint $table) {
            $table->id();
            $table->integer('ups_id');
            $table->float('voltage');
            $table->timestamp('timestamp');
            $table->index(['ups_id', 'timestamp']);
        });
    }

    public function down(): void
    {
        Schema::dropIfExists('voltages');
    }
};


